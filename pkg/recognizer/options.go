package recognizer

type recognizerOptions struct {
	locations []string
	prompt    string
}

// Option configures a recognizer.
type Option func(*recognizerOptions)

// WithLocations adds location names to the recognizer's initial prompt,
// improving transcription accuracy for place names.
func WithLocations(locations []string) Option {
	return func(o *recognizerOptions) {
		o.locations = locations
	}
}

// WithPrompt replaces the recognizer's initial prompt, for programs that listen for other requests than a GCI does.
func WithPrompt(prompt string) Option {
	return func(o *recognizerOptions) {
		o.prompt = prompt
	}
}

// initialPrompt returns the configured prompt, or the prompt for a GCI with the given callsign.
func (o *recognizerOptions) initialPrompt(callsign string) string {
	if o.prompt != "" {
		return o.prompt
	}
	return prompt(callsign, o.locations)
}
