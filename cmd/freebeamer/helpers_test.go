package main

import "io"

// mhdMonitor runs `freebeamer mhd monitor` with args.
func mhdMonitor(args []string, stdout, stderr io.Writer) error {
	return run(append([]string{"mhd", "monitor"}, args...), stdout, stderr)
}
