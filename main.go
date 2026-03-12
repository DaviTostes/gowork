package main

import (
	"context"
	"fmt"
	"gowork/internal/tools"
	"os"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/compat_oai/openai"
)

func main() {
	ctx := context.Background()

	g := genkit.Init(ctx, genkit.WithPlugins(&openai.OpenAI{
		APIKey: os.Getenv("OPENAI_API_KEY"),
	}))

	openBrowserTool := genkit.DefineTool(g, "open_browser", "Open link in the default browser",
		func(ctx *ai.ToolContext, input struct{ Url string }) (string, error) {
			fmt.Printf("🌐 open_browser: %s\n", input.Url)
			return "", tools.OpenDefaultBrowser(input.Url)
		},
	)

	fetchPageTool := genkit.DefineTool(g, "fetch_page", "Fetch the text content and links of a URL",
		func(ctx *ai.ToolContext, input struct{ Url string }) (string, error) {
			fmt.Printf("🔧 fetch_page: %s\n", input.Url)
			return tools.FetchPageContent(input.Url)
		},
	)

	if len(os.Args) < 2 {
		fmt.Println("Usage: gowork {prompt}")
		return
	}

	prompt := os.Args[1]

	start := time.Now()
	resp, err := genkit.Generate(ctx, g,
		ai.WithModelName("openai/gpt-5"),
		ai.WithSystem(`You are a browser assistant. Your job is to find and open exactly what the user asks for.

You have two tools:
- fetch_page: fetches the text content and links of a URL  
- open_browser: opens a URL in the user's default browser

Rules:
- NEVER ask the user any questions, ever
- NEVER explain what you are doing, just do it
- NEVER open a search results page or listing page — always go one level deeper to the actual page
- Only call open_browser when you have verified the page is exactly what the user wants
- Only respond after opening, with one short confirmation line

Search strategy:
- Start with a direct search, extract the most relevant links, then fetch each candidate to verify before opening
- If results are not good enough, try a different search engine or query — but be decisive, don't loop forever
- For products: open the specific product page, not a category or search listing
- For videos: open the specific video page, not a search results page
- For profiles: open the profile directly`),
		ai.WithPrompt(prompt),
		ai.WithTools(openBrowserTool, fetchPageTool),
		ai.WithMaxTurns(500),
	)
	if err != nil {
		panic(err)
	}

	duration := time.Since(start)

	fmt.Println(resp.Text())
	fmt.Println("Took: " + duration.String())
}
