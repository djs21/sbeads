package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// NewRememberCmd stores a durable project memory.
func NewRememberCmd() *cobra.Command {
	var (
		keyFlag  string
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "remember [key] [value]",
		Short: "Store a durable project memory",
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			var key, value string
			if keyFlag != "" {
				key = strings.TrimSpace(keyFlag)
				value = strings.Join(args, " ")
			} else {
				if len(args) < 2 {
					return errors.New("usage: sbeads remember <key> <value> (or --key <key> <value>)")
				}
				key = strings.TrimSpace(args[0])
				value = strings.Join(args[1:], " ")
			}
			if key == "" {
				return errors.New("memory key cannot be empty")
			}
			if strings.TrimSpace(value) == "" {
				return errors.New("memory value cannot be empty")
			}
			if err := appCtx.Storage.SetMemory(key, value); err != nil {
				return fmt.Errorf("storing memory: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, map[string]string{"key": key, "value": value, "status": "remembered"})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Remembered: %s\n", key)
			return nil
		},
	}
	cmd.Flags().StringVar(&keyFlag, "key", "", "Memory key when value is single-word or multi-word content")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// NewRecallCmd reads one or all project memories.
func NewRecallCmd() *cobra.Command {
	var (
		keyFlag  string
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "recall [key]",
		Short: "Recall a project memory or list all memories",
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			key := strings.TrimSpace(keyFlag)
			if key == "" && len(args) > 0 {
				key = strings.TrimSpace(args[0])
			}
			if key != "" {
				mem, err := appCtx.Storage.GetMemory(key)
				if err != nil {
					return fmt.Errorf("recalling memory: %w", err)
				}
				if mem == nil {
					return fmt.Errorf("memory not found: %s", key)
				}
				if jsonFlag {
					return writeJSON(cmd, map[string]string{"key": mem.Key, "value": mem.Value})
				}
				fmt.Fprintln(cmd.OutOrStdout(), mem.Value)
				return nil
			}
			memories, err := appCtx.Storage.ListMemories()
			if err != nil {
				return fmt.Errorf("listing memories: %w", err)
			}
			if jsonFlag {
				items := make([]map[string]string, 0, len(memories))
				for _, m := range memories {
					items = append(items, map[string]string{"key": m.Key, "value": m.Value})
				}
				return writeJSON(cmd, items)
			}
			if len(memories) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No memories")
				return nil
			}
			for _, m := range memories {
				fmt.Fprintf(cmd.OutOrStdout(), "%s = %s\n", m.Key, m.Value)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&keyFlag, "key", "", "Memory key to recall")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// NewForgetCmd deletes a project memory.
func NewForgetCmd() *cobra.Command {
	var (
		keyFlag  string
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "forget [key]",
		Short: "Delete a project memory",
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			key := strings.TrimSpace(keyFlag)
			if key == "" && len(args) > 0 {
				key = strings.TrimSpace(args[0])
			}
			if key == "" {
				return errors.New("memory key is required")
			}
			if err := appCtx.Storage.DeleteMemory(key); err != nil {
				return fmt.Errorf("forgetting memory: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, map[string]string{"key": key, "status": "forgotten"})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Forgot: %s\n", key)
			return nil
		},
	}
	cmd.Flags().StringVar(&keyFlag, "key", "", "Memory key to delete")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
