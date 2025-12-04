package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/user/vocapp/internal/data"
	"github.com/user/vocapp/internal/handlers"
	"github.com/user/vocapp/internal/platform"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "vocapp-server",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Initialize logger
		logger := platform.NewLogger()

		// Load MongoDB URI from environment variable or default
		mongoURI := os.Getenv("MONGODB_URI")
		if mongoURI == "" {
			mongoURI = "mongodb://localhost:27017" // Default to local MongoDB
		}

		// Connect to MongoDB
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		db, err := data.Connect(ctx, mongoURI)
		if err != nil {
			logger.Error("Failed to connect to MongoDB", "error", err)
			os.Exit(1)
		}
		defer db.Disconnect(ctx)

		// Create repository
		dictRepo := data.NewDictionaryRepo(db.Client.Database("vocapp"))

		// Create handlers
		wordsHandler := handlers.NewWordsHandler(dictRepo)
		searchHandler := handlers.NewSearchHandler(dictRepo) // New search handler

		// Setup HTTP server
		router := http.NewServeMux()

		// Apply authentication middleware to all routes
		protectedRouter := http.NewServeMux()
		protectedRouter.HandleFunc("POST /words", wordsHandler.CreateWord)
		protectedRouter.HandleFunc("GET /words", wordsHandler.ListWords)
		protectedRouter.HandleFunc("GET /search/words", searchHandler.SearchWords)
		protectedRouter.HandleFunc("PUT /words/{id}", wordsHandler.UpdateWord)
		protectedRouter.HandleFunc("DELETE /words/{id}", wordsHandler.DeleteWord)

		router.Handle("/", platform.MockAuthMiddleware(protectedRouter)) // Apply middleware here

		server := &http.Server{
			Addr:    ":8080",
			Handler: router,
			// ReadTimeout:  5 * time.Second,
			// WriteTimeout: 10 * time.Second,
			// IdleTimeout:  120 * time.Second,
		}

		logger.Info("Starting server", "addr", server.Addr)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.vocapp-server.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".vocapp-server" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".vocapp-server")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}