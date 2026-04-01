package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var cfgDir = filepath.Join(os.Getenv("HOME"), ".obsygnal")
var cfgFile = filepath.Join(cfgDir, "token.json")

func main() {
	root := &cobra.Command{Use: "obsygnal"}

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate against backend",
		RunE: func(cmd *cobra.Command, args []string) error {
			var username, password, host string
			host, _ = cmd.Flags().GetString("host")
			if host == "" {
				host = "http://localhost:8080"
			}
			username, _ = cmd.Flags().GetString("username")
			password, _ = cmd.Flags().GetString("password")
			if username == "" || password == "" {
				return fmt.Errorf("username and password required")
			}
			return doLogin(host, username, password)
		},
	}
	loginCmd.Flags().StringP("username", "u", "", "username")
	loginCmd.Flags().StringP("password", "p", "", "password")
	loginCmd.Flags().StringP("host", "h", "", "backend host")

	runCmd := &cobra.Command{
		Use:   "run [title]",
		Short: "Create a task and run an agent",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host, _ := cmd.Flags().GetString("host")
			if host == "" {
				host = "http://localhost:8080"
			}
			title := args[0]
			input := map[string]interface{}{"message": "from-cli"}
			return doRun(host, title, input)
		},
	}
	runCmd.Flags().StringP("host", "h", "", "backend host")

	root.AddCommand(loginCmd, runCmd)
	if err := root.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func doLogin(host, username, password string) error {
	body := map[string]string{"username": username, "password": password}
	b, _ := json.Marshal(body)
	resp, err := http.Post(host+"/auth/login", "application/json", bytesFrom(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		bs, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("login failed: %s", string(bs))
	}
	var data map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return err
	}
	token := data["token"]
	if token == "" {
		return fmt.Errorf("no token in response")
	}
	if err := os.MkdirAll(cfgDir, 0700); err != nil {
		return err
	}
	return ioutil.WriteFile(cfgFile, []byte(token), 0600)
}

func doRun(host, title string, input map[string]interface{}) error {
	token, err := ioutil.ReadFile(cfgFile)
	if err != nil {
		return fmt.Errorf("please login first: %v", err)
	}
	b, _ := json.Marshal(map[string]interface{}{"title": title, "input": input})
	req, _ := http.NewRequest("POST", host+"/tasks", bytesFrom(b))
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", string(token)))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	bs, _ := ioutil.ReadAll(resp.Body)
	fmt.Println(string(bs))
	return nil
}

// tiny helper to avoid importing bytes in many places
func bytesFrom(b []byte) *readerFromBytes { return &readerFromBytes{b: b} }

type readerFromBytes struct{ b []byte }

func (r *readerFromBytes) Read(p []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.b)
	r.b = r.b[n:]
	return n, nil
}
func (r *readerFromBytes) Close() error { return nil }
