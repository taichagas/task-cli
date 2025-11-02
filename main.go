// read user input
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

// the properties need to be capitalized so that Marshal have access to it
type todo struct {
	Id int `json:"id"`
	Title string `json:"title"`
	IsCompleted bool `json:"completed"`
}

var todos []todo

func (t *todo) add(item todo) {

}

func readInput() {
	commands := []int{1, 2, 3}
	reader := bufio.NewReader(os.Stdin)
	message := "\n1 - Create todo\n2 - List todos\n3 - Exit\n\nChoose an option and press enter > "
	fmt.Print(message)
	cmd, _ := reader.ReadString('\n')

	intCmd, err := strconv.Atoi(cmd[:len(cmd) - 1])
	var condition bool = false
	// validates user input
	for !condition {
		if err == nil && slices.Contains(commands, intCmd) {
			condition = true
		} else {
			fmt.Println("Invalid commmand: ", intCmd)
			readInput()
		}
	}

	switch intCmd {
	case 1:
		handleAddTodo()
		readInput()
	case 2:
		handleListTodos()
		readInput()
	case 3:
		os.Exit(1)
	}
}

func main() {
	readInput()
}

func handleAddTodo() {
	loadTodos()

	fmt.Print("\nEnter todo and press enter > ")
	// reads user input
	reader := bufio.NewReader(os.Stdin)
	task, _ := reader.ReadString('\n')
	
	// add to list
	todos = append(todos, todo{ Id: len(todos) + 1, Title: task[:len(task) - 1], IsCompleted: false })
	
	jsonTodos, _ := json.Marshal(todos)
	
	err := os.WriteFile("todolist.json", jsonTodos, 0666)
	if err != nil {
		log.Fatal(err)
	}
}

func handleListTodos() {
	fmt.Printf("\n%-4s %-10s %-50s %s\n", "ID", "STATUS", "DESCRIPTION", "CREATED")
	fmt.Println(strings.Repeat("-", 90))
	loadTodos()
	
	for _, todo := range todos {
		fmt.Printf("%-4d %-10v %-50s\n", todo.Id, todo.IsCompleted, todo.Title)
	}
	fmt.Println(strings.Repeat("-", 90))
}

func loadTodos() []todo {
	data, err := os.ReadFile("todolist.json")
	if err != nil {
		if !os.IsNotExist(err) {
			log.Fatal("Error reading todolist.json:", err)
		}
	}

	if err == nil {
		json.Unmarshal(data, &todos)
	}

	return todos
}