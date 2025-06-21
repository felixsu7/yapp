/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jaswdr/faker/v2"
	"github.com/spf13/cobra"
)

var (
	host        string
	username    string
	email       string
	password    string
	displayName string
	amount      int
	fakerMode   bool
	tokensFile  string
)

func registerValues(username, email, password, displayName string) url.Values {
	form := make(url.Values)
	form.Set("username", username)
	form.Set("email", email)
	form.Set("password", password)
	form.Set("display_name", displayName)
	return form
}

func register(cmd *cobra.Command, args []string) {
	client := http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: time.Second * 5,
	}

	if !fakerMode {
		form := registerValues(username, email, password, displayName)
		resp, err := client.PostForm(host+"/register", form)
		if err != nil {
			panic(err)
		}

		if resp.StatusCode != http.StatusMovedPermanently {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Println(err)
			}
			fmt.Println("Not OK: ", resp.Status, resp.Header, string(body))
			return
		}

		var sessionToken string
		for _, cookie := range resp.Cookies() {
			if cookie.Name == "session_token" {
				sessionToken = cookie.Value
				break
			}
		}

		fmt.Println("OK: ", sessionToken)
		return
	}
	f := faker.New()
	sessionsTokens := make([]string, amount)
	var successes int

	for i := range amount {
		before := time.Now()
		fakeName := f.Person().FirstName() + " " + f.Person().LastName()
		fakeUsername := strings.ReplaceAll(fakeName, " ", "")
		fakeEmail := f.Internet().Email()
		fakePassword := password
		fakeDisplayName := fakeName
		form := registerValues(fakeUsername, fakeEmail, fakePassword, fakeDisplayName)
		fmt.Printf("Entry #%d > (%s, %s, %s, %s)\n", i, fakeUsername, fakeEmail, fakePassword, fakeDisplayName)

		resp, err := client.PostForm(host+"/register", form)
		if err != nil {
			fmt.Printf("Entry #%d < ERROR: %s\n", i, err.Error())
			continue
		}

		if resp.StatusCode != http.StatusMovedPermanently {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				panic(err)
			}
			fmt.Printf("Entry #%d < FAILURE:%s %s %s\n", i, resp.Status, resp.Header, string(body))
			continue
		}

		var sessionToken string
		for _, cookie := range resp.Cookies() {
			if cookie.Name == "session_token" {
				sessionToken = cookie.Value
				break
			}
		}

		sessionsTokens[i] = sessionToken

		fmt.Printf("Entry #%d < SUCCESS: %s, took %s\n", i, sessionToken, time.Since(before).String())
		successes++
	}

	fmt.Printf("%d Entries succeeded out of %d\n", successes, amount)

	if tokensFile != "" {
		data := strings.Join(slices.DeleteFunc(sessionsTokens, func(s string) bool { return s == "" }), "\n")
		file, err := os.OpenFile(tokensFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec
		if err != nil {
			panic(err)
		}
		_, err = file.WriteString(data + "\n")
		if err != nil {
			panic(err)
		}
		file.Close() //nolint:gosec
		fmt.Println("Successfully appended the tokens into", tokensFile)
	}
}

// registerCmd represents the register command
var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Registers a new user through the POST /register route",
	Long:  ``,
	Run:   register,
}

func init() {
	rootCmd.AddCommand(registerCmd)

	registerCmd.PersistentFlags().StringVar(&host, "host", "http://localhost:8080", "")

	registerCmd.PersistentFlags().StringVarP(&username, "username", "u", "", "")
	registerCmd.PersistentFlags().StringVarP(&email, "email", "e", "", "")
	registerCmd.PersistentFlags().StringVarP(&password, "password", "p", "password123", "")
	registerCmd.PersistentFlags().StringVarP(&displayName, "displayName", "d", "", "")

	registerCmd.PersistentFlags().IntVarP(&amount, "amount", "n", 10, "Amount of users to register when using faker mode.")
	registerCmd.PersistentFlags().BoolVarP(&fakerMode, "faker", "f", false, "When true, ignores the username, email and display name parameters and instead use faker to generate these, amount of users to register can be set.")
	registerCmd.PersistentFlags().StringVarP(&tokensFile, "tokensFile", "w", "", "If not empty, will append the session tokens separated by newline into the specified file.")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// registerCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// registerCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
