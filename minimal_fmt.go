package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// Minimal printf implementation to reduce binary size
func printf(format string, args ...interface{}) {
	//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
	if _, err := os.Stdout.Write([]byte(sprintf(format, args...))); err != nil {
		fmt.Fprintf(os.Stderr, "Error in printf: %v\n", err)
	}
}

func fprintf(w io.Writer, format string, args ...interface{}) {
	fprintfTo(w, format, args...)
}

func sprintf(format string, args ...interface{}) string {
	var buf []byte
	buf = appendf(buf, format, args...)
	return string(buf)
}

//nolint:goprintffuncname // Created custom functions on purpose to optimize executable file size a bit
func fprintfTo(w io.Writer, format string, args ...interface{}) {
	var buf []byte
	buf = appendf(buf, format, args...)
	if _, err := w.Write(buf); err != nil {
		fmt.Fprintf(os.Stderr, "Error in fprintf: %v\n", err)
	}
}

// Simple appendf function with reduced complexity
func appendf(buf []byte, format string, args ...interface{}) []byte {
	argIndex := 0
	i := 0

	for i < len(format) {
		if format[i] == '%' && i+1 < len(format) {
			switch format[i+1] {
			case 's':
				if argIndex < len(args) {
					if str, ok := args[argIndex].(string); ok {
						buf = append(buf, str...)
					}
					argIndex++
				}
				i += 2
			case 'd':
				if argIndex < len(args) {
					if num, ok := args[argIndex].(int); ok {
						buf = append(buf, strconv.Itoa(num)...)
					}
					argIndex++
				}
				i += 2
			case '%':
				buf = append(buf, '%')
				i += 2
			default:
				// Handle %06d format
				if i+3 < len(format) && format[i+1:i+4] == "06d" {
					if argIndex < len(args) {
						if num, ok := args[argIndex].(int); ok {
							str := strconv.Itoa(num)
							// Pad with zeros to 6 digits
							for len(str) < 6 {
								str = "0" + str
							}
							buf = append(buf, str...)
						}
						argIndex++
					}
					i += 4
				} else {
					buf = append(buf, format[i])
					i++
				}
			}
		} else {
			buf = append(buf, format[i])
			i++
		}
	}

	return buf
}

// Simple print functions
//
//nolint:gocritic // builtinShadowDecl: Created custom functions on purpose to optimize executable file size a bit
func print(args ...interface{}) {
	for i, arg := range args {
		if i > 0 {
			//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
			if _, err := os.Stdout.Write([]byte(" ")); err != nil {
				fmt.Fprintf(os.Stderr, "Error in print: %v\n", err)
			}
		}
		switch v := arg.(type) {
		case string:
			//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
			if _, err := os.Stdout.Write([]byte(v)); err != nil {
				fmt.Fprintf(os.Stderr, "Error in print: %v\n", err)
			}
		case int:
			//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
			if _, err := os.Stdout.Write([]byte(strconv.Itoa(v))); err != nil {
				fmt.Fprintf(os.Stderr, "Error in print: %v\n", err)
			}
		default:
			//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
			if _, err := os.Stdout.Write([]byte("?")); err != nil {
				fmt.Fprintf(os.Stderr, "Error in print: %v\n", err)
			}
		}
	}
}

//nolint:gocritic // builtinShadowDecl: Created custom functions on purpose to optimize executable file size a bit
func println(args ...interface{}) {
	print(args...)
	//nolint:gocritic // preferStringWriter: Writing in binary file on purpose to optimize executable file size a bit
	if _, err := os.Stdout.Write([]byte("\n")); err != nil {
		fmt.Fprintf(os.Stderr, "Error in println: %v\n", err)
	}
}
