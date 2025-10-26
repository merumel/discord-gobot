package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

var (
    Token string
	consumerKey = ""
	consumerSecret = ""
	accessToken = ""
	accessSecret = ""
	discordBotToken = ""
)

func init() {
    flag.StringVar(&Token, "t", discordBotToken, "Bot Token")
    flag.Parse()
}

func main() {
	
    // Create a new Discord session using the provided bot token.
    dg, err := discordgo.New("Bot " + Token)
    if err != nil {
        fmt.Println("error creating Discord session,", err)
        return
    }

    // Register the messageCreate func as a callback for MessageCreate events.
    dg.AddHandler(messageCreate)

    // In this example, we only care about receiving message events.
    dg.Identify.Intents = discordgo.IntentsGuildMessages

    // Open a websocket connection to Discord and begin listening.
    err = dg.Open()
    if err != nil {
        fmt.Println("error opening connection,", err)
        return
    }

    // Wait here until CTRL-C or other term signal is received.
    fmt.Println("Bot is now running. Press CTRL-C to exit.")
    sc := make(chan os.Signal, 1)
    signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
    <-sc

    // Cleanly close down the Discord session.
    dg.Close()
}
// This function will be called (due to AddHandler above) every time a new
// message is created on any channel that the authenticated bot has access to.
func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {

    // Ignore all messages created by the bot itself
    // This isn't required in this specific example but it's a good practice.
    if m.Author.ID == s.State.User.ID {
        return
    }

	if strings.Contains(m.Content, "/twitter.com") {
        // Message contains "/twitter.com", perform actions
		twitterURL := m.Content
		tweetID, err := extractTweetID(twitterURL)
		if err != nil {
			log.Fatal("Failed to extract tweet ID:", err)
		}
		// Create a new HTTP client
		client := &http.Client{}

		// Prepare the Twitter API request
		baseURL := "https://api.twitter.com/1.1/statuses/show.json"
		req, err := http.NewRequest("GET", baseURL, nil)
		if err != nil {
			log.Fatal("Failed to create API request:", err)
		}

		// Add tweet ID as a query parameter
		query := req.URL.Query()
		query.Add("id", tweetID)
		req.URL.RawQuery = query.Encode()

		// Add Twitter API credentials to the request headers
		req.Header.Add("Authorization", createAuthorizationHeader("AAAAAAAAAAAAAAAAAAAAAOu%2BogEAAAAAYn32RKHBsJim0aVz01waii7Jevg%3Dnhi9EfoRCAU3x3hzo3v9KgszhTGKGe94Ukqnbsy2D06qJKpFWU"))

		// Send the request to the Twitter API
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal("Failed to send API request:", err)
		}
		defer resp.Body.Close()

		// Read the response body
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatal("Failed to read API response:", err)
		}

		// Parse the JSON response
		var tweet map[string]interface{}
		err = json.Unmarshal(body, &tweet)
		if err != nil {
			log.Fatal("Failed to parse JSON response:", err)
		}

		// Print tweet details
		fmt.Println("Tweet ID:", tweet["id_str"])
		fmt.Println("Text:", tweet["text"])
		fmt.Println("User:", tweet["user"].(map[string]interface{})["screen_name"])
		
		_, error := s.ChannelMessageSend(m.ChannelID, "twitter link detected. you are a nigger.")
		if err != nil {
			fmt.Println(error)
		}
    }
}

func extractTweetID(urlStr string) (string, error) {
	parts := strings.Split(urlStr, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		part := parts[i]
		if part != "" {
			// Check if the part contains a query parameter and remove it
			if idx := strings.Index(part, "?"); idx != -1 {
				part = part[:idx]
			}
			return part, nil
		}
	}
	return "", fmt.Errorf("tweet ID not found in URL")
}

func createAuthorizationHeader(bearerToken string) string {
	return "Bearer " + bearerToken
}