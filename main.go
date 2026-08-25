package main

import (
	"flag"
	"fmt"
	"os"

	"blasius-cf/internal/api"
	"blasius-cf/internal/format"
	"blasius-cf/internal/local"
	"blasius-cf/internal/params"
	"blasius-cf/internal/plate"
	"blasius-cf/internal/thickness"
	"blasius-cf/internal/threshold"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "local":
		err = runLocal(os.Args[2:])
	case "plate":
		err = runPlate(os.Args[2:])
	case "serve":
		err = runServe(os.Args[2:])
	case "help", "-h", "--help":
		usage(os.Stdout)
		return
	default:
		fmt.Fprintf(os.Stderr, "blasius-cf: unknown subcommand %q\n\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "blasius-cf:", err)
		os.Exit(1)
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `usage: blasius-cf <subcommand> [flags]

subcommands:
  local -config file.json           compute local c_f, delta, delta*, theta
  plate -config file.json           compute whole-plate C_F and laminar check
  serve [-addr :8080]               start resident HTTP API server`)
}

func runLocal(args []string) error {
	fs := flag.NewFlagSet("local", flag.ContinueOnError)
	config := fs.String("config", "", "path to JSON request file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *config == "" {
		return fmt.Errorf("local needs -config")
	}
	in, err := params.LoadLocal(*config)
	if err != nil {
		return err
	}
	if err := params.ValidateLocal(in); err != nil {
		return err
	}
	r := computeLocal(in)
	lines := format.LocalLines(r)
	fmt.Println(format.Join(lines))
	return nil
}

func computeLocal(in params.LocalInput) params.LocalResult {
	rex := in.U * in.X / in.Nu
	return params.LocalResult{
		U:         in.U,
		Nu:        in.Nu,
		X:         in.X,
		ReX:       rex,
		Cf:        local.Cf(in.U, in.Nu, in.X),
		Delta:     local.Delta(in.U, in.Nu, in.X),
		DeltaStar: thickness.Displacement(in.U, in.Nu, in.X),
		Theta:     thickness.Momentum(in.U, in.Nu, in.X),
		Ratio:     thickness.Ratio(in.U, in.Nu, in.X),
	}
}

func runPlate(args []string) error {
	fs := flag.NewFlagSet("plate", flag.ContinueOnError)
	config := fs.String("config", "", "path to JSON request file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *config == "" {
		return fmt.Errorf("plate needs -config")
	}
	in, err := params.LoadPlate(*config)
	if err != nil {
		return err
	}
	if err := params.ValidatePlate(in); err != nil {
		return err
	}
	thr := threshold.DefaultReL
	reL, cf, laminar, err := plate.Summary(in.U, in.Nu, in.L, thr)
	if err != nil {
		return err
	}
	r := params.PlateResult{
		U:         in.U,
		Nu:        in.Nu,
		L:         in.L,
		ReL:       reL,
		CF:        cf,
		Laminar:   laminar,
		Threshold: thr,
	}
	fmt.Println(format.Join(format.PlateLines(r)))
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	webDir := fs.String("web", "", "path to web static files (empty = no web)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg := api.Config{Addr: *addr, WebDir: *webDir, ThresholdReL: threshold.DefaultReL}
	srv := api.New(cfg)
	fmt.Fprintf(os.Stderr, "blasius-cf: listening on %s (no web frontend)\n", *addr)
	return srv.ListenAndServe()
}
