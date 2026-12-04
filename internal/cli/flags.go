package cli

import "github.com/spf13/pflag"

// addYesFlag defines --yes, which remove and apply need to change GitHub.
func addYesFlag(flags *pflag.FlagSet) *bool {
	return flags.Bool("yes", false, "apply the changes instead of previewing them")
}

// addNoColorFlag defines --no-color for every command that colors its output.
func addNoColorFlag(flags *pflag.FlagSet) *bool {
	return flags.Bool("no-color", false, "disable colors (also off when piped or with NO_COLOR set)")
}

// argValue is a flag value whose type, such as FILE|URL, names it in help;
// unlike a backquoted name in the usage, it keeps completion descriptions clean.
type argValue struct {
	typ   string
	value string
	onSet func(string)
}

func (v *argValue) String() string { return v.value }

func (v *argValue) Type() string { return v.typ }

func (v *argValue) Set(value string) error {
	v.value = value
	if v.onSet != nil {
		v.onSet(value)
	}
	return nil
}
