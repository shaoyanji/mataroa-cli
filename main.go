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
		base = "https://mataroa.blog/api"
	}
	return base, apiKey
}

func main() {
	root := &cobra.Command{
		Use:   "mataroa",
		Short: "Mataroa.blog CLI",
		Long:  "Manage your Mataroa blog posts, drafts, pages, and comments. Base: https://mataroa.blog/api (override with MATAROA_API_BASE). Auth via MATAROA_API_KEY.",
	}

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Get blog info (GET /api/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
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
		Short: "List all posts (GET /api/posts/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/posts/", nil)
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
		Short: "Get a post by slug (GET /api/posts/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/posts/"+args[0]+"/", nil)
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
		Short: "Create a new post (POST /api/posts/). Reads stdin if --json omitted.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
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
			out, err := client.do("POST", "/posts/", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	postCreateCmd.Flags().String("json", "", "JSON with title, body, published_at")
	root.AddCommand(postCreateCmd)

	postUpdateCmd := &cobra.Command{
		Use:   "post-update <slug> [--json <json>]",
		Short: "Update a post (PATCH /api/posts/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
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
			out, err := client.do("PATCH", "/posts/"+args[0]+"/", payload)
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
		Short: "Delete a post (DELETE /api/posts/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("DELETE", "/posts/"+args[0]+"/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(postDeleteCmd)

	pageListCmd := &cobra.Command{
		Use:   "page-list",
		Short: "List all pages (GET /api/pages/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/pages/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(pageListCmd)

	pageGetCmd := &cobra.Command{
		Use:   "page-get <slug>",
		Short: "Get a page by slug (GET /api/pages/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/pages/"+args[0]+"/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(pageGetCmd)

	pageCreateCmd := &cobra.Command{
		Use:   "page-create [--json <json>]",
		Short: "Create a new page (POST /api/pages/). Reads stdin if --json omitted.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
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
			out, err := client.do("POST", "/pages/", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	pageCreateCmd.Flags().String("json", "", "JSON with title, slug, body, is_hidden")
	root.AddCommand(pageCreateCmd)

	pageUpdateCmd := &cobra.Command{
		Use:   "page-update <slug> [--json <json>]",
		Short: "Update a page (PATCH /api/pages/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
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
			out, err := client.do("PATCH", "/pages/"+args[0]+"/", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	pageUpdateCmd.Flags().String("json", "", "JSON fields to update")
	root.AddCommand(pageUpdateCmd)

	pageDeleteCmd := &cobra.Command{
		Use:   "page-delete <slug>",
		Short: "Delete a page (DELETE /api/pages/<slug>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("DELETE", "/pages/"+args[0]+"/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(pageDeleteCmd)

	commentListCmd := &cobra.Command{
		Use:   "comment-list",
		Short: "List all comments (GET /api/comments/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/comments/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentListCmd)

	commentPendingCmd := &cobra.Command{
		Use:   "comment-pending",
		Short: "List pending comments (GET /api/comments/pending/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/comments/pending/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentPendingCmd)

	commentPostListCmd := &cobra.Command{
		Use:   "comment-post-list <post-slug>",
		Short: "List comments for a post (GET /api/posts/<slug>/comments/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/posts/"+args[0]+"/comments/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentPostListCmd)

	commentGetCmd := &cobra.Command{
		Use:   "comment-get <comment-id>",
		Short: "Get a comment by ID (GET /api/comments/<id>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("GET", "/comments/"+args[0]+"/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentGetCmd)

	commentApproveCmd := &cobra.Command{
		Use:   "comment-approve <comment-id>",
		Short: "Approve a comment (POST /api/comments/<id>/approve/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("POST", "/comments/"+args[0]+"/approve/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentApproveCmd)

	commentDeleteCmd := &cobra.Command{
		Use:   "comment-delete <comment-id>",
		Short: "Delete a comment (DELETE /api/comments/<id>/)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			base, apiKey := loadConfig()
			if apiKey == "" {
				return fmt.Errorf("MATAROA_API_KEY not set")
			}
			client := NewClient(base, apiKey)
			out, err := client.do("DELETE", "/comments/"+args[0]+"/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(commentDeleteCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}