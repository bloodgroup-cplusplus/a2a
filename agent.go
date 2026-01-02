package a2a

import (
	"fmt"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagnet"
)

// conceptual example: defining hierarchy
// Define individual agents

func main() {

	greeter, _ := llmagnet.New(llmagnet.Config{Name: "Greeter"})
	taskDoer, _ := agent.New(agent.Config{Name: "TaskExecutor"})

	coordinator, _ := llmagnet.New(llmagnet.Config{
		Name:        "Coordinator",
		Model:       m,
		Description: "I coordinate greetings and tasks",
		SubAgents:   []agent.Agent{greeter, taskDoer},
	})
	fmt.Println(coordinator)
}
