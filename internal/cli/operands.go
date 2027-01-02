package cli

import (
	"flag"
	"fmt"
)

// Keep only registration metadata. A flag.Value can contain private input.
type optionValueError struct {
	command, name, usage string
	repeated, omitHint   bool
}

func (e *optionValueError) Error() string {
	if e.repeated {
		return "--" + e.name + " cannot be repeated"
	}
	return "flag needs an argument: --" + e.name
}

func parseFlagsOnly(fs *flag.FlagSet, args []string) error {
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 && !helpRequestedByFlag(fs) {
		return fmt.Errorf("%s accepts no positional arguments", fs.Name())
	}
	return nil
}

func helpRequestedByFlag(fs *flag.FlagSet) bool {
	f := fs.Lookup("help")
	return f != nil && f.Value.String() == "true"
}

func supplied(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

// Some references (task titles and saved filter names) span several words.
func checkOperand(fs *flag.FlagSet, alternative string, multiword bool) error {
	if fs.NArg() == 0 {
		return nil
	}
	if alternative != "" && supplied(fs, alternative) {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("%s cannot combine --%s with positional arguments", fs.Name(), alternative)}
	}
	if !multiword && fs.NArg() > 1 {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("%s accepts at most one positional argument", fs.Name())}
	}
	return nil
}

func repeatableFlag(value flag.Value) bool {
	switch value.(type) {
	case *multiValue, *inboxLabels:
		return true
	}
	return isFlagBool(value)
}

// A trailing delimiter alone supplies no operands to a flagless command.
func hasExtraOperands(args []string) bool {
	return len(args) > 1 || len(args) == 1 && args[0] != "--"
}

func checkPlanSource(fs *flag.FlagSet) error {
	if supplied(fs, "plan") && (fs.NArg() > 0 || supplied(fs, "instruction")) {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("%s accepts either --plan or an instruction", fs.Name())}
	}
	return nil
}
