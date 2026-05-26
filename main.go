package main

// Import packages
import (
	"net/http"
	"github.com/gin-gonic/gin"
	"errors"
)

// Define our data struct, similiar to type in TS
type todo struct { 			// Converted to json
	ID			string		`json:"id"`
	Item		string		`json:"item"`
	Completed	bool		`json:"completed"`
}

// Create todos array
var todos = []todo { // array yang berisi struct dari todo
	{ID: "1", Item: "Cuci piring", Completed: true},
	{ID: "2", Item: "Beresin kamar", Completed: false},
	{ID: "3", Item: "Cuci piring", Completed: false},
}

// context, similiar to req
func getTodos(context *gin.Context) {
	context.IndentedJSON(http.StatusOK, todos)
}

// Will returning todo or error
func getTodoById(id string) (*todo, error) {
	for i, t := range todos {
		if t.ID == id {
			return &todos[i], nil
		}
	}

	return nil, errors.New("Todo not found!")
}

func addTodos(context *gin.Context) {
	// Create new variable newTodo with type of todo
	var newTodo todo

	// Bind request JSON body into newTodo variable
	if err := context.BindJSON(&newTodo); err != nil {
		return 
	}

	todos = append(todos, newTodo)

	context.IndentedJSON(http.StatusCreated, newTodo)
}

// Function handler for getTodoById
func getTodo(context *gin.Context) {
	// Extract dynamic id (params)
	id := context.Param("id")
	todo, err := getTodoById(id)

	// Jika error
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "Todo not found"})
		return
	}

	context.IndentedJSON(http.StatusOK, todo)
}

func toggleTodoStatus(context *gin.Context) {
	// Extract dynamic id (params)
	id := context.Param("id")
	todo, err := getTodoById(id)

	// Jika error
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "Todo not found"})
		return
	}

	todo.Completed = !todo.Completed

	context.IndentedJSON(http.StatusOK, todo)
}

func main() {
	// Similiar to app.listen
	router := gin.Default()
	router.GET("/todos", getTodos)
	router.GET("/todos/:id", getTodo)
	router.PATCH("/todos/:id", toggleTodoStatus)
	router.POST("todos", addTodos)
	router.Run("localhost: 9090")
}