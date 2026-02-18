package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Client struct {
	Base   string
	APIKey string
	Client *http.Client
}

func NewClient(base, apiKey string) *Client {
	return &Client{
		Base:   strings.TrimSuffix(base, "/"),
		APIKey: apiKey,
		Client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	var buf io.Reader
	if body != nil {
		js, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(js)
	}
	url := c.Base + path
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func loadConfig() (base, apiKey string) {
	apiKey = os.Getenv("MATAROA_API_KEY")
	if base = os.Getenv("MATAROA_API_BASE"); base == "" {
		if blog := os.Getenv("MATAROA_BLOG_URL"); blog != "" {
			base = strings.TrimSuffix(blog, "/") + "/api/v1"
		}
	}
	return base, apiKey
}

func main() {
	root := &cobra.Command{
		Use:   "mataroa",
		Short: "Mataroa.blog CLI",
		Long:  "Manage your Mataroa blog posts and drafts. Configure via MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY.",
	}

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Get blog info",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(infoCmd)

	postListCmd := &cobra.Command{
		Use:   "post-list",
		Short: "List published posts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/posts", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(postListCmd)

	postGetCmd := &cobra.Command{
		Use:   "post-get <slug>",
		Short: "Get a post by slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/posts/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(postGetCmd)

	postCreateCmd := &cobra.Command{
		Use:   "post-create [--json <json>]",
		Short: "Create a new post (reads stdin if --json omitted)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("POST", "/posts", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	postCreateCmd.Flags().String("json", "", "Post JSON (fields like title, content, etc.)")
	root.AddCommand(postCreateCmd)

	postUpdateCmd := &cobra.Command{
		Use:   "post-update <slug> [--json <json>]",
		Short: "Update a post (PATCH)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("PATCH", "/posts/"+args[0], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	postUpdateCmd.Flags().String("json", "", "JSON fields to update")
	root.AddCommand(postUpdateCmd)

	postDeleteCmd := &cobra.Command{
		Use:   "post-delete <slug>",
		Short: "Delete a post",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("DELETE", "/posts/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(postDeleteCmd)

	draftListCmd := &cobra.Command{
		Use:   "draft-list",
		Short: "List drafts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/drafts", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(draftListCmd)

	draftGetCmd := &cobra.Command{
		Use:   "draft-get <slug>",
		Short: "Get a draft by slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/drafts/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(draftGetCmd)

	draftCreateCmd := &cobra.Command{
		Use:   "draft-create [--json <json>]",
		Short: "Create a new draft (reads stdin if --json omitted)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("POST", "/drafts", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	draftCreateCmd.Flags().String("json", "", "Draft JSON")
	root.AddCommand(draftCreateCmd)

	draftUpdateCmd := &cobra.Command{
		Use:   "draft-update <slug> [--json <json>]",
		Short: "Update a draft (PATCH)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(base, apiKey)
			out, err := client.do("PATCH", "/drafts/"+args[0], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	draftUpdateCmd.Flags().String("json", "", "JSON fields to update")
	root.AddCommand(draftUpdateCmd)

	draftDeleteCmd := &cobra.Command{
		Use:   "draft-delete <slug>",
		Short: "Delete a draft",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if base == "" || apiKey == "" {
				return fmt.Errorf("set MATAROA_API_BASE or MATAROA_BLOG_URL + MATAROA_API_KEY")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("DELETE", "/drafts/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(draftDeleteCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}