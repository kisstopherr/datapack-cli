package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type metadata struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

func main() {
	if len(os.Args) < 2 {
		printGeneralHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "create":
		if len(os.Args) < 3 {
			fmt.Println("Error: you must provide a name")
			fmt.Println("Usage: dpk create <name> [flags]")
			return
		}
		handleCreate(os.Args[2:])

	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: you must provide a name")
			fmt.Println("Usage: datapack add <name> [flags]")
			return
		}
		handleAdd(os.Args[2:])

	case "build":
		handleBuild()

	case "help":
		handleHelp(os.Args[2:])

	default:
		fmt.Println("Unknown command:", command)
		fmt.Println("Use 'dpk help' for a list of commands.")
	}
}

func printGeneralHelp() {
	fmt.Println("Datapack CLI - Command List")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  dpk <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  create <NAME> [flags]   Create a new datapack project")
	fmt.Println("  add <NAME> [flags]      Add a new mcfunction file (optionally linked to load/tick)")
	fmt.Println("  build                   Build the datapack")
	fmt.Println("  help [COMMAND]          Show help for a specific command")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println(`  dpk create "Factory Game" -namespace="fg" -pack_format=81 -description="A factory game in Minecraft"`)
	fmt.Println(`  dpk add init -load`)
	fmt.Println(`  dpk help create`)
}

func handleHelp(args []string) {
	if len(args) == 0 {
		printGeneralHelp()
		return
	}

	switch args[0] {
	case "create":
		fmt.Println("Usage: datapack create <NAME> [flags]")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  -description   Description of the datapack (default: 'A datapack')")
		fmt.Println("  -pack_format   Minecraft pack format number (default: 88)")
		fmt.Println("  -namespace     Namespace for the pack (default: same as <NAME>)")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println(`  dpk create "Factory Game" -namespace="fg" -pack_format=81 -description="A factory game"`)
	case "add":
		fmt.Println("Usage: datapack add <NAME> [flags]")
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  -load   Connect the new file to load.mcfunction")
		fmt.Println("  -tick   Connect the new file to tick.mcfunction")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println(`  dpk add setup -load`)
		fmt.Println(`  dpk add logic -tick`)
	case "build":
		fmt.Println("Usage: dpk build")
		fmt.Println("  Build the datapack (functionality TBD).")
	default:
		fmt.Printf("Unknown command '%s'. Use 'dpk help' to see all commands.\n", args[0])
	}
}

func handleCreate(args []string) {
	name := args[0]
	flags := args[1:]

	createFlagSet := flag.NewFlagSet("create", flag.ExitOnError)
	descriptionPtr := createFlagSet.String("description", "A datapack", "Description of the datapack")
	packFormatPtr := createFlagSet.Int("pack_format", 88, "Pack format number for the datapack")
	namespacePtr := createFlagSet.String("namespace", name, "Namespace for the pack, defaults to the name of the pack")

	err := createFlagSet.Parse(flags)
	if err != nil {
		fmt.Println("Error parsing flags:", err)
		return
	}

	fmt.Println("Creating datapack:", name)
	fmt.Println("Description:", *descriptionPtr)
	fmt.Println("Pack format #:", *packFormatPtr)
	fmt.Println("Namespace:", *namespacePtr)

	createFolders(name, *descriptionPtr, *packFormatPtr, *namespacePtr)
}

func handleBuild() {
	fmt.Println("Building datapack...")
}

func createFolders(name string, description string, packFormat int, namespace string) {
	tagsFunctionsPath := fmt.Sprintf("./%s/data/minecraft/tags/function", name)
	err := os.MkdirAll(tagsFunctionsPath, 0755)
	if err != nil {
		fmt.Printf("Error creating nested folders: %v\n", err)
		return
	}

	tagFunctionPath := fmt.Sprintf("./%s/data/%s/function", name, namespace)
	structurePath := fmt.Sprintf("./%s/data/%s/structure", name, namespace)

	for _, path := range []string{tagFunctionPath, structurePath} {
		if err := os.MkdirAll(path, 0755); err != nil {
			fmt.Printf("Error creating nested folders: %v\n", err)
			return
		}
	}

	createFiles(name, description, packFormat, namespace)
}

func createFiles(name string, description string, packFormat int, namespace string) {
	createMetadataFile(name, namespace)

	tagFunctionPath := fmt.Sprintf("./%s/data/minecraft/tags/function/", name)
	writeFile(filepath.Join(tagFunctionPath, "tick.json"), []byte(fmt.Sprintf("{\n\t\"values\": [\"%s:tick\"]\n}", namespace)))
	writeFile(filepath.Join(tagFunctionPath, "load.json"), []byte(fmt.Sprintf("{\n\t\"values\": [\"%s:load\"]\n}", namespace)))

	packMeta := fmt.Sprintf(`{
		"pack": {
			"pack_format": %d,
			"description": "%s"
		}
	}`, packFormat, description)
	writeFile(filepath.Join(name, "pack.mcmeta"), []byte(packMeta))

	functionPath := fmt.Sprintf("./%s/data/%s/function", name, namespace)
	writeFile(filepath.Join(functionPath, "load.mcfunction"), []byte(fmt.Sprintf("tellraw @a {\"text\":\"%s has loaded.\",\"color\":\"yellow\"}\n", name)))
	writeFile(filepath.Join(functionPath, "tick.mcfunction"), []byte(fmt.Sprintf("# %s's tick.mcfunction.\n# Place code to run every tick here.\n", name)))
}

func writeFile(path string, content []byte) {
	if err := os.WriteFile(path, content, 0644); err != nil {
		fmt.Printf("Error writing file %s: %v\n", path, err)
	}
}

func createMetadataFile(name string, namespace string) {
	dir := filepath.Join(".", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		return
	}

	meta := metadata{Name: name, Namespace: namespace}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		fmt.Printf("Error encoding metadata: %v\n", err)
		return
	}

	filePath := filepath.Join(dir, ".metadatapack")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		fmt.Printf("Error writing metadata file: %v\n", err)
	}
}

func handleAdd(args []string) {
	fileName := strings.ToLower(args[0])
	flags := args[1:]

	addFlagSet := flag.NewFlagSet("add", flag.ExitOnError)
	loadPtr := addFlagSet.Bool("load", false, "Connects the load.mcfunction to the new file")
	tickPtr := addFlagSet.Bool("tick", false, "Connects the tick.mcfunction to the new file")
	addFlagSet.Parse(flags)

	data, err := os.ReadFile(".metadatapack")
	if err != nil {
		fmt.Println("Failed to read .metadatapack file:", err)
		return
	}

	var meta metadata
	if err := json.Unmarshal(data, &meta); err != nil {
		fmt.Println("Failed to parse metadata:", err)
		return
	}

	functionPath := fmt.Sprintf("./data/%s/function", meta.Namespace)
	newFilePath := filepath.Join(functionPath, fmt.Sprintf("%s.mcfunction", fileName))
	content := []byte(fmt.Sprintf("# %s.mcfunction", fileName))

	fmt.Printf("Added '%s' to the project\n", fileName)

	if *loadPtr {
		appendFunction(filepath.Join(functionPath, "load.mcfunction"), fmt.Sprintf("function %s:%s\n", meta.Namespace, fileName))
		fmt.Printf("Connected '%s' to the load.mcfunction\n", fileName)
	}
	if *tickPtr {
		appendFunction(filepath.Join(functionPath, "tick.mcfunction"), fmt.Sprintf("function %s:%s\n", meta.Namespace, fileName))
		fmt.Printf("Connected '%s' to the tick.mcfunction\n", fileName)
	}

	writeFile(newFilePath, content)
}

func appendFunction(filePath string, line string) {
	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Failed to open file:", err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		fmt.Println("Failed to write:", err)
	}
}
