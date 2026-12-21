package greetings

import "fmt"

// Hello returns a greeting for the named person.
func Hello(name string) string {
	return format("Hi", name)
}

// format is unexported: only code inside package greetings can call it.
func format(prefix, name string) string {
	return fmt.Sprintf("%v, %v. Welcome!", prefix, name)
}

// Describe shows how three format verbs print the same value.
func Describe(name string) string {
	return fmt.Sprintf("%%v = %v | %%q = %q | %%T = %T", name, name, name)
}
