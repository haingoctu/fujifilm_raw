package main

import (
	"encoding/xml"
	"flag" // Added for command-line argument parsing
	"fmt"
	"os"            // For file system operations and program exit
	"path/filepath" // Added for cross-platform path joining
	"strings"
)

func main() {
	// The main flag set is used for global flags or to parse the subcommand itself.
	// For this example, we'll just parse the subcommand directly from flag.Args().
	flag.Usage = printGlobalUsage // Set custom usage function for the main program
	flag.Parse()

	if len(flag.Args()) == 0 {
		fmt.Println("Please provide a command.")
		printGlobalUsage()
		os.Exit(1)
	}

	command := flag.Args()[0] // The first non-flag argument is our subcommand

	switch command {
	case "clarity": // Renamed from "edit" to "clarity" as per request
		handleClarityCommand(flag.Args()[1:]) // Pass remaining arguments to the subcommand handler
	case "list":
		handleListCommand(flag.Args()[1:]) // Pass remaining arguments to the subcommand handler
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printGlobalUsage()
		os.Exit(1)
	}
}

// handleClarityCommand processes the 'clarity' subcommand.
func handleClarityCommand(args []string) {
	clarityFlagSet := flag.NewFlagSet("clarity", flag.ExitOnError)
	clarityFlagSet.Usage = func() {
		fmt.Fprintf(clarityFlagSet.Output(), "Usage of %s clarity:\n", os.Args[0])
		fmt.Fprintf(clarityFlagSet.Output(), "  %s clarity --clarity <value> --dir <path>\n", os.Args[0])
		clarityFlagSet.PrintDefaults()
	}

	clarityValuePtr := clarityFlagSet.Int("clarity", -999, "Set clarity value (integer between -4 and 4)")
	dirPtr := clarityFlagSet.String("dir", "", "Directory to apply clarity changes to (e.g., containing .FP2 files)")

	clarityFlagSet.Parse(args)

	// Validate required flags
	if *clarityValuePtr == -999 {
		fmt.Println("Error: The 'clarity' command requires the --clarity flag.")
		clarityFlagSet.Usage()
		os.Exit(1)
	}
	if *dirPtr == "" {
		fmt.Println("Error: The 'clarity' command requires the --dir flag.")
		clarityFlagSet.Usage()
		os.Exit(1)
	}

	// Validate clarity value range
	clarity := *clarityValuePtr
	if clarity < -4 || clarity > 4 {
		fmt.Printf("Error: Clarity value must be an integer between -4 and 4. Got %d\n", clarity)
		clarityFlagSet.Usage()
		os.Exit(1)
	}

	editClarity(*dirPtr)
}

// handleListCommand processes the 'list' subcommand.
func handleListCommand(args []string) {
}

// printGlobalUsage prints the overall usage instructions for the program.
func printGlobalUsage() {
	fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s <command> [options]\n", os.Args[0])
	fmt.Println("\nCommands:") // Updated description for clarity command
	fmt.Println("  clarity Set clarity for an FP2 file(s) in a directory")
	fmt.Println("  list    List .FP2 files in a directory") // Kept "list" command as is
	fmt.Println("\nUse '%s <command> --help' for command-specific options.\n", os.Args[0])
}

type FP2 struct {
	XMLName       xml.Name `xml:"ConversionProfile"`
	PropertyGroup struct {
		Device                string    `xml:"device,attr"`
		Version               string    `xml:"version,attr"`
		Label                 string    `xml:"label,attr"`
		SerialNumber          string    `xml:"SerialNumber"`
		TetherRAWConditonCode string    `xml:"TetherRAWConditonCode"`
		Editable              string    `xml:"Editable"`
		SourceFileName        string    `xml:"SourceFileName"`
		Fileerror             string    `xml:"Fileerror"`
		RotationAngle         string    `xml:"RotationAngle"`
		StructVer             string    `xml:"StructVer"`
		IOPCode               string    `xml:"IOPCode"`
		ShootingCondition     string    `xml:"ShootingCondition"`
		FileType              string    `xml:"FileType"`
		ImageSize             string    `xml:"ImageSize"`
		ImageQuality          string    `xml:"ImageQuality"`
		ExposureBias          string    `xml:"ExposureBias"`
		DynamicRange          string    `xml:"DynamicRange"`
		WideDRange            string    `xml:"WideDRange"`
		FilmSimulation        string    `xml:"FilmSimulation"`
		BlackImageTone        string    `xml:"BlackImageTone"`
		MonochromaticColorRG  string    `xml:"MonochromaticColor_RG"`
		GrainEffect           string    `xml:"GrainEffect"`
		GrainEffectSize       string    `xml:"GrainEffectSize"`
		ChromeEffect          string    `xml:"ChromeEffect"`
		ColorChromeBlue       string    `xml:"ColorChromeBlue"`
		SmoothSkinEffect      string    `xml:"SmoothSkinEffect"`
		WBShootCond           string    `xml:"WBShootCond"`
		WhiteBalance          string    `xml:"WhiteBalance"`
		WBShiftR              string    `xml:"WBShiftR"`
		WBShiftB              string    `xml:"WBShiftB"`
		WBColorTemp           string    `xml:"WBColorTemp"`
		HighlightTone         string    `xml:"HighlightTone"`
		ShadowTone            string    `xml:"ShadowTone"`
		Color                 string    `xml:"Color"`
		Sharpness             string    `xml:"Sharpness"`
		NoisReduction         string    `xml:"NoisReduction"`
		Clarity               string    `xml:"Clarity"`
		LensModulationOpt     string    `xml:"LensModulationOpt"`
		ColorSpace            string    `xml:"ColorSpace"`
		HDR                   *struct{} `xml:"HDR"` // Changed to *struct{} for self-closing tag
		DigitalTeleConv       string    `xml:"DigitalTeleConv"`
		PortraitEnhancer      *struct{} `xml:"PortraitEnhancer"` // Changed to *struct{} for self-closing tag
	} `xml:"PropertyGroup"`
}

// editClarity updates the Clarity field within the PropertyGroup of an FP2 struct.
func editClarity(dir string, clarityValue string) {
	readFP2(dir)
}

func readFP2(dir string) ([]*FP2, error) { // Changed return type to slice of pointers and error
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("error reading directory %s: %w", dir, err)
	}

	var fp2Files []*FP2 // Initialize an empty slice to store pointers to FP2 structs

	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip directories
		}

		if strings.HasSuffix(entry.Name(), ".FP2") {
			filePath := filepath.Join(dir, entry.Name())
			fmt.Printf("Processing file: %s\n", filePath)

			content, err := os.ReadFile(filePath)
			if err != nil {
				fmt.Printf("Warning: Could not read file %s: %v\n", filePath, err)
				continue // Skip to the next file
			}

			var fp2 FP2                        // Declare a struct
			err = xml.Unmarshal(content, &fp2) // Unmarshal into its address
			if err != nil {
				fmt.Printf("Warning: Could not unmarshal XML from file %s: %v\n", filePath, err)
				continue // Skip to the next file
			}

			fp2Files = append(fp2Files, &fp2) // Append the address of the struct
		}
	}

	if len(fp2Files) == 0 {
		return nil, fmt.Errorf("no valid .FP2 files found in directory %s", dir)
	}

	return fp2Files, nil
}
