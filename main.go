/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"github.com/armylong/go-library/service/command"
	"github.com/armylong/trae-llm-testing-dogfood-2-210/internal"
)

func main() {
	command.Go(func(command command.BaseCommand) {
		internal.RegisterCmd(command)
		internal.RegisterWeb(command)
	})
}
