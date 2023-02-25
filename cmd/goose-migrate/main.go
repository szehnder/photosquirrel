package main

import (
	"flag"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	_ "github.com/szehnder/imagehoarder/migrations"
	"github.com/szehnder/imagehoarder/pkg/config"
	"log"
	"os"
)

var (
	flags = flag.NewFlagSet("goose", flag.ExitOnError)
)

func main() {
	if err := flags.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
	args := flags.Args()
	//if len(args) < 3 {
	//	flags.Usage()
	//	return
	//}

	conf, err := config.LoadConfig()

	command := args[0]
	// some commands like 'reset' are all you need to say, others like migrate require additional arg like 'up' or 'down'
	if command == "migrate" {
		command = args[1]
	}

	db, err := goose.OpenDBWithDriver("postgres", conf.Goose.DBString)
	if err != nil {
		log.Fatalf("goose: failed to open DB: %v\n", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Fatalf("goose: failed to close DB: %v\n", err)
		}
	}()
	arguments := []string{}
	if len(args) > 2 {
		arguments = append(arguments, args[2:]...)
	}
	dir := "migrations"

	if err := goose.Run(command, db, dir, arguments...); err != nil {
		log.Fatalf("goose %v: %v", command, err)
	}
}
