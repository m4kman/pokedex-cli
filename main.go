package main

func main() {
	config := config{
		commands: getCommands(),
	}

	startRepl(&config)
}
