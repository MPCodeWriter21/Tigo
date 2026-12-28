package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/MPCodeWriter21/Tigo/internal/cli"
	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
)

// The value of `version` is supposed to be set using `-ldflags` during build time. If not set, it defaults to "dev".
// `go build -ldflags="-X main.version=$(git rev-parse --short HEAD)" ./cmd/tigo` will set the `version` variable to the current git commit hash.
var version = "dev"

func main() {
	// Extract --root anywhere in the arguments before other parsing.
	var rootFlag string
	var rootFromFlag bool
	rawArgs := os.Args[1:]
	filteredArgs := make([]string, 0, len(rawArgs))
	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if arg == "--root" {
			if i+1 >= len(rawArgs) {
				fmt.Fprintln(os.Stderr, "Error: --root requires a path")
				os.Exit(2)
			}
			rootFlag = rawArgs[i+1]
			rootFromFlag = true
			i++
			continue
		}
		if strings.HasPrefix(arg, "--root=") {
			rootFlag = strings.TrimPrefix(arg, "--root=")
			rootFromFlag = true
			continue
		}
		filteredArgs = append(filteredArgs, arg)
	}
	os.Args = append([]string{os.Args[0]}, filteredArgs...)

	// Scan os.Args for -c before flag.Parse so everything after -c is treated as the CLI command,
	// not consumed as unknown flags by the flag package.
	var cliMode bool
	var cliArgs []string
	if idx := slices.Index(os.Args[1:], "-c"); idx >= 0 {
		cliMode = true
		pos := idx + 1 // absolute index of "-c" in os.Args
		cliArgs = os.Args[pos+1:]
		os.Args = os.Args[:pos]
	}

	helpFlag := flag.Bool("h", false, "Show the help")
	helpLongFlag := flag.Bool("help", false, "Show the help")
	versionFlag := flag.Bool("v", false, "Show the version")
	versionLongFlag := flag.Bool("version", false, "Show the version")
	defaultConfigFlag := flag.Bool("default-config", false, "Print the default configuration")
	userConfigPathFlag := flag.Bool("user-config-path", false, "Print the path to the user configuration")

	flag.Usage = func() {
		fmt.Println("tigo [root] [options]")
		fmt.Println()
		fmt.Println("By default tigo looks for a `.tigo` directory in the current directory or")
		fmt.Println("its parents and use that as the root directory of tasks. If `.tigo` does not")
		fmt.Println("exist, it will use `$HOME/.local/share/tigo`.")
		fmt.Println("An explicit root may be a repository containing `.tigo` or a `.tigo` store.")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("    -h --help             Show this help and exit")
		fmt.Println("    -v --version          Show the version and exit")
		fmt.Println("    --root <path>         Pin task store root (or repository containing .tigo)")
		fmt.Println("    --default-config      Print the default configuration and exit")
		fmt.Println("    --user-config-path    Print the path to the user configuration and exit")
		fmt.Println("    -c <command> [...]    Run a CLI command (use 'help' for available commands)")
		fmt.Println()
		fmt.Println("Environment:")
		fmt.Println("    TIGO_ROOT             Default value for --root")
		fmt.Println()
		fmt.Println("CLI Commands:")
		cli.PrintHelp()
	}

	flag.Parse()

	if *helpFlag || *helpLongFlag {
		flag.Usage()
		os.Exit(0)
	}

	if *versionFlag || *versionLongFlag {
		fmt.Printf("tigo-%s\n", version)
		os.Exit(0)
	}

	if *defaultConfigFlag {
		fmt.Println("# yaml-language-server: $schema=https://raw.githubusercontent.com/MPCodeWriter21/Tigo/master/schemas/config.schema.json")
		fmt.Println("# This is the default configuration for Tigo. You can copy this to your `config.yaml` and modify it as needed.")
		fmt.Println()
		fmt.Println("sort_by: id              # Sort tasks by id, priority, due-date, or title")
		fmt.Println("default_priority: 50     # The default priority for new tasks")
		fmt.Println("frame_style: round       # The style of the frames (round, double, single)")
		fmt.Println("show_closed: false       # Whether to show closed tasks in the list by default")
		fmt.Println("due_color_enabled: true  # Whether to color the due date based on how close it is")
		fmt.Println("tag_sort_order: none     # Sort tags: none, alphabetical, reverse-alphabetical, length, reverse-length")
		fmt.Println("theme: default           # Built-in or custom theme name (default = classic ANSI scheme)")
		fmt.Println("ui:")
		fmt.Println("  mouse: true            # Enable terminal mouse support")
		fmt.Println("  watch: true            # Auto-refresh the task list when task files change")
		fmt.Println("  watch_interval: 1000   # Task file watcher polling interval in milliseconds")
		fmt.Println("  theme_dir: \"\"           # Directory of custom palette TOML files (empty uses the user themes directory)")
		os.Exit(0)
	}

	if *userConfigPathFlag {
		userConfigPath, err := config.UserConfigPath()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user config directory: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(userConfigPath)
		os.Exit(0)
	}

	rootPath := ""
	usingGlobalStore := false
	var explicitRoot string
	switch {
	case rootFromFlag:
		explicitRoot = rootFlag
	case flag.Arg(0) != "":
		explicitRoot = flag.Arg(0)
	case os.Getenv("TIGO_ROOT") != "":
		explicitRoot = os.Getenv("TIGO_ROOT")
	}
	if explicitRoot != "" {
		resolved, err := db.ResolveExplicitRoot(explicitRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		rootPath = resolved
	} else if localRoot, ok := db.FindLocalRoot(); ok {
		rootPath = localRoot
	} else {
		rootPath = db.ResolveRoot()
		usingGlobalStore = true
	}
	cfg, err := config.LoadConfig(rootPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: config error, using defaults: %v\n", err)
		cfg = config.DefaultConfig()
		ui.StartupConfigError(err)
	}

	if cliMode {
		if usingGlobalStore {
			fmt.Fprintf(os.Stderr, "Warning: no .tigo directory found; using global store at %s\n", rootPath)
		}
		if len(cliArgs) == 0 {
			cli.Run(rootPath, cfg, []string{"help"})
			return
		}
		if err := cli.Run(rootPath, cfg, cliArgs); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if usingGlobalStore {
		fmt.Fprintf(os.Stderr, "Warning: no .tigo directory found; using global store at %s\n", rootPath)
	}
	err = db.Init(rootPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing database: %v\n", err)
		os.Exit(1)
	}

	err = ui.Run(rootPath, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running UI: %v\n", err)
		os.Exit(1)
	}
}
