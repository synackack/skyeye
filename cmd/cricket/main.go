// Command cricket listens on the radio for calls to an airborne battlefield controller, and hands them to a script in the
// running mission. It never talks: the mission answers. At most it plays gunfire behind the voice of the mission. It runs beside skyeye and shares nothing with it but the speech
// model's file.
package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
	"github.com/rs/zerolog/log"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/dharmab/skyeye/internal/cli"
	"github.com/dharmab/skyeye/pkg/battlefield"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/recognizer"
	"github.com/dharmab/skyeye/pkg/simpleradio"
	srs "github.com/dharmab/skyeye/pkg/simpleradio/types"
)

// Version is set by the build.
var Version = "devel"

const (
	recognitionTimeout = 30 * time.Second
	shutdownTimeout    = 10 * time.Second
)

func loadConfig() (*viper.Viper, error) {
	flags := pflag.NewFlagSet("cricket", pflag.ContinueOnError)
	configFile := flags.String("config-file", "cricket.yaml", "Path to config file")
	flags.Bool("version", false, "Print the version")
	flags.String("log-level", "info", "Log level (error, warn, info, debug, trace)")
	flags.String("callsign", "Cricket", "Callsign the pilots use")
	flags.String("client-name", "Cricket listener", "Name in the SRS client list")
	flags.StringSlice("ignored-client-names", []string{"Cricket"}, "SRS clients that are not listened to, such as the mission's own voice")
	flags.String("coalition", "blue", "Coalition to listen to (blue, red)")
	flags.String("srs-server-address", "localhost:5002", "Address of the SRS server")
	flags.String("srs-eam-password", "", "SRS external AWACS mode password")
	flags.StringSlice("srs-frequencies", []string{"267.0AM", "132.0AM", "30.0FM"}, "List of SRS frequencies to listen on")
	flags.StringSlice("fac-callsigns", []string{"Lobo", "Boxer", "Swamp", "Gator", "Bison", "Beaver"}, "Callsigns of the forward air controllers")
	flags.StringSlice("fac-frequencies", []string{}, "List of SRS frequencies of the forward air controllers. Without any, calls to them are not understood")
	flags.String("gunfire-client-name", "Gunfire", "Name in the SRS client list while gunfire is played. Empty for no gunfire")
	flags.String("whisper-model", "", "Path to whisper.cpp model")
	flags.String("link-folder", "", "Folder through which the mission script takes requests")
	flags.StringSlice("sectors", []string{}, "Names of places that pilots use in requests")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return nil, err
	}
	v := viper.New()
	if err := v.BindPFlags(flags); err != nil {
		return nil, err
	}
	if v.GetBool("version") {
		return v, nil
	}
	v.SetConfigFile(*configFile)
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	return v, nil
}

// list reads a list that can be written as "a,b" or as a YAML list.
func list(v *viper.Viper, key string) []string {
	return strings.FieldsFunc(strings.Join(v.GetStringSlice(key), ","), func(r rune) bool { return r == ',' })
}

type listener struct {
	radio      *simpleradio.Client
	recognizer recognizer.Recognizer
	parser     *battlefield.Parser
	link       *battlefield.Link
	// facRecognizer expects the calls to forward air controllers.
	facRecognizer recognizer.Recognizer
	facs          *battlefield.FACs
	// facRadios are the frequencies of the forward air controllers.
	facRadios []srs.Radio
}

// isFAC returns true if the radio is on a frequency of the forward air controllers.
func (l *listener) isFAC(radio srs.Radio) bool {
	return slices.ContainsFunc(l.facRadios, radio.IsSameFrequency)
}

// parse finds the request in a text, if there is one.
func (l *listener) parse(text string, isFAC bool) *battlefield.Request {
	if len(l.facRadios) > 0 {
		if request := l.facs.Parse(text, isFAC); request != nil || isFAC {
			return request
		}
	}
	return l.parser.Parse(text)
}

// handle recognizes one transmission and hands over the request in it, if there is one.
func (l *listener) handle(ctx context.Context, transmission simpleradio.Transmission) {
	at := time.Now()
	ctx, cancel := context.WithTimeout(ctx, recognitionTimeout)
	defer cancel()
	isFAC := l.isFAC(transmission.Radio)
	ears := l.recognizer
	if isFAC {
		ears = l.facRecognizer
	}
	text, err := ears.Recognize(ctx, transmission.Audio, transmission.ClientName, true)
	if err != nil {
		log.Error().Err(err).Msg("error recognizing audio sample")
		return
	}
	megahertz := transmission.Radio.Frequency / 1e6
	logger := log.With().Str("client", transmission.ClientName).Float64("frequency", megahertz).Uint64("unit", transmission.UnitID).Str("text", strings.TrimSpace(text)).Stringer("clockTime", time.Since(at)).Logger()
	request := l.parse(text, isFAC)
	if request == nil {
		logger.Info().Msg("recognized audio, no request")
		return
	}
	request.CorrectCallsign(transmission.ClientName)
	logger = logger.With().Any("request", request).Logger()
	err = l.link.Send(at, battlefield.Caller{Name: transmission.ClientName, UnitID: transmission.UnitID, Frequency: megahertz}, request)
	switch {
	case errors.Is(err, battlefield.ErrNoMission):
		logger.Warn().Msg("recognized audio, but the running mission takes no requests")
	case err != nil:
		logger.Error().Err(err).Msg("recognized audio, but could not hand over the request")
	default:
		logger.Info().Msg("recognized audio, handed over the request")
	}
}

func (l *listener) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case transmission := <-l.radio.Receive():
			l.handle(ctx, transmission)
		}
	}
}

// radiosFrom reads a list of frequencies such as "267.0AM".
func radiosFrom(frequencies []string) []srs.Radio {
	radios := make([]srs.Radio, 0, len(frequencies))
	for _, frequency := range cli.LoadFrequencies(frequencies) {
		radios = append(radios, srs.Radio{Frequency: frequency.Frequency.Hertz(), Modulation: frequency.Modulation})
	}
	return radios
}

func main() {
	v, err := loadConfig()
	if errors.Is(err, pflag.ErrHelp) {
		return
	}
	if err != nil {
		cli.SetupZerolog("info", "pretty")
		log.Fatal().Err(err).Msg("failed to load configuration")
	}
	cli.SetupZerolog(v.GetString("log-level"), "pretty")
	log.Info().Str("version", Version).Msg("Cricket listener")
	if v.GetBool("version") {
		return
	}
	if v.GetString("link-folder") == "" || v.GetString("whisper-model") == "" {
		log.Fatal().Msg("link-folder and whisper-model are required")
	}
	var coalition coalitions.Coalition = coalitions.Blue
	if v.GetString("coalition") == "red" {
		coalition = coalitions.Red
	}

	facRadios := radiosFrom(list(v, "fac-frequencies"))
	radios := append(radiosFrom(list(v, "srs-frequencies")), facRadios...)
	facCallsigns := list(v, "fac-callsigns")
	// The voices of the mission must not be taken for pilots, and neither must the gunfire.
	ignored := append(list(v, "ignored-client-names"), facCallsigns...)
	gunner := v.GetString("gunfire-client-name")
	if gunner != "" {
		ignored = append(ignored, gunner)
	}

	model, err := whisper.New(v.GetString("whisper-model"))
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load whisper model")
	}
	config := srs.ClientConfiguration{
		Address:                   v.GetString("srs-server-address"),
		ConnectionTimeout:         10 * time.Second,
		ClientName:                v.GetString("client-name"),
		ExternalAWACSModePassword: v.GetString("srs-eam-password"),
		Coalition:                 coalition,
		Radios:                    radios,
		IgnoredClientNames:        ignored,
		Mute:                      true,
	}
	radio, err := simpleradio.NewClient(config)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to SRS")
	}

	callsign := v.GetString("callsign")
	l := &listener{
		radio:      radio,
		recognizer: recognizer.NewWhisperRecognizer(&model, callsign, recognizer.WithPrompt(battlefield.Prompt(callsign, list(v, "sectors")))),
		parser:     battlefield.NewParser(callsign),
		link:       battlefield.NewLink(v.GetString("link-folder")),

		facRecognizer: recognizer.NewWhisperRecognizer(&model, callsign, recognizer.WithPrompt(battlefield.FACPrompt(facCallsigns))),
		facs:          battlefield.NewFACs(callsign, facCallsigns),
		facRadios:     facRadios,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() { // in case a routine hangs
		<-ctx.Done()
		time.Sleep(shutdownTimeout)
		os.Exit(1)
	}()
	var wg sync.WaitGroup
	wg.Go(func() { l.run(ctx) })
	if gunner != "" && len(facRadios) > 0 {
		config.ClientName, config.Mute, config.TransmitOnly = gunner, false, true
		wg.Go(func() { playGunfire(ctx, l.link, config) })
	}
	if err := radio.Run(ctx, &wg); err != nil && !errors.Is(err, context.Canceled) {
		cancel()
		log.Error().Err(err).Msg("error running SRS client")
	}
	wg.Wait()
}
