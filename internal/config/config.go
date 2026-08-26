package config

import "flag"

type Config struct {
	DataDir    string
	ListenAddr string
	IssueDays  int
}

func Default() Config {
	return Config{
		DataDir:   "./var/certflow",
		ListenAddr: "127.0.0.1:8088",
		IssueDays:  30,
	}
}

func FromArgs(args []string) (Config, error) {
	cfg := Default()
	flags := flag.NewFlagSet("certflow", flag.ContinueOnError)
	flags.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "path to store data")
	flags.StringVar(&cfg.ListenAddr, "listen", cfg.ListenAddr, "listen address")
	flags.IntVar(&cfg.IssueDays, "issue-days", cfg.IssueDays, "default issue validity in days")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

