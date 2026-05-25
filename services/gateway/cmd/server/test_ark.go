package main

import (
	"context"
	"fmt"
	"os"
	"shortvideo/services/gateway/internal/service"
)

func main() {
	os.Setenv("VOLC_ARK_API_KEY", "ark-f7e30cd6-8faf-43ce-9147-72e411a8db22-a3c54")
	os.Setenv("VOLC_ARK_MODEL", "ep-20260514111117-s7m8b")
	
	llm := service.NewVolcLLMFromEnv()
	if !llm.Enabled() {
		fmt.Println("LLM not enabled")
		return
	}
	
	resp, err := llm.Chat(context.Background(), "You are a helpful assistant.", "Hello, can you hear me?")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Response: %s\n", resp)
}
