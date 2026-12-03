package game

import (
	"errors"
	"fmt"
)

// Option is one choice a game offers in the room before a match, such as a
// difficulty [spec Q17]. The game declares it in Info.Options; the app
// shows it in the room, only the host changes it, and everyone sees the
// value. Every value is one of Choices: a switch is two choices (「關」,
// 「開」), a number is the numbers on offer.
type Option struct {
	Key     string   // stable: kept in rooms, settings and MatchSetup.Options
	Label   string   // shown, e.g. 「難度」
	Choices []string // shown, in order; the player steps through them
	Default int      // index into Choices
}

// Options are chosen values: each option's Key to an index into its
// Choices. A match's are complete: Info.Resolve fills in and corrects them.
type Options map[string]int

// Adjuster is optional on a game's rules. After the host changes the option
// changed, Adjust returns the options to use instead: one choice may stand
// for others (a difficulty sets the speeds it means), or a value may no
// longer fit (fewer teams than players). The framework resolves what it
// returns again.
type Adjuster interface {
	Adjust(o Options, changed string) Options
}

func (o Option) validate() error {
	switch {
	case !validID(o.Key):
		return fmt.Errorf("game: option %q: invalid key (letters, digits, - and _ only)", o.Key)
	case o.Label == "":
		return fmt.Errorf("game: option %q has no label", o.Key)
	case len(o.Choices) == 0:
		return fmt.Errorf("game: option %q has no choices", o.Key)
	case o.Default < 0 || o.Default >= len(o.Choices):
		return fmt.Errorf("game: option %q: default %d is not one of its %d choices", o.Key, o.Default, len(o.Choices))
	}
	return nil
}

func validateOptions(opts []Option) error {
	seen := map[string]bool{}
	for _, o := range opts {
		if err := o.validate(); err != nil {
			return err
		}
		if seen[o.Key] {
			return fmt.Errorf("game: two options are called %q", o.Key)
		}
		seen[o.Key] = true
	}
	return nil
}

// Option finds the option with key.
func (i Info) Option(key string) (Option, bool) {
	for _, o := range i.Options {
		if o.Key == key {
			return o, true
		}
	}
	return Option{}, false
}

// Resolve is o made complete and valid for the game: an option not set, or
// set to a choice it does not have, takes its default; keys the game does
// not declare are dropped. A nil o is every option's default.
func (i Info) Resolve(o Options) Options {
	out := make(Options, len(i.Options))
	for _, opt := range i.Options {
		v, ok := o[opt.Key]
		if !ok || v < 0 || v >= len(opt.Choices) {
			v = opt.Default
		}
		out[opt.Key] = v
	}
	return out
}

// ErrUnknownOption is a change to an option the game does not have.
var ErrUnknownOption = errors.New("game: no such option")

// Set is o with option key moved to choice v, then adjusted by a (if not
// nil) and resolved. v outside the choices is an error, as is a key the
// game does not declare.
func (i Info) Set(o Options, key string, v int, a Adjuster) (Options, error) {
	opt, ok := i.Option(key)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownOption, key)
	}
	if v < 0 || v >= len(opt.Choices) {
		return nil, fmt.Errorf("game: option %q has no choice %d", key, v)
	}
	out := i.Resolve(o)
	out[key] = v
	if a != nil {
		out = i.Resolve(a.Adjust(out, key))
	}
	return out, nil
}

// Choice is the label of option key's value in o, as shown.
func (i Info) Choice(o Options, key string) string {
	opt, ok := i.Option(key)
	if !ok {
		return ""
	}
	return opt.Choices[i.Resolve(o)[key]]
}
