package config

import "flag"

func loadFromFlags(cfg *Config) {
	flag.StringVar(&cfg.AuthUser, "user", cfg.AuthUser, "Username")
	flag.StringVar(&cfg.AuthPassword, "password", cfg.AuthPassword, "Password")
	flag.StringVar(&cfg.AuthProject, "project", cfg.AuthProject, "Project")

	flag.StringVar(&cfg.ImageID, "image", cfg.ImageID, "Image ID")
	flag.StringVar(&cfg.FlavorID, "flavor", cfg.FlavorID, "Flavor ID")
	flag.StringVar(&cfg.NetworkID, "network", cfg.NetworkID, "Network ID")

	flag.StringVar(&cfg.VMName, "name", cfg.VMName, "VM name")
	flag.IntVar(&cfg.TimeoutSec, "timeout", cfg.TimeoutSec, "Timeout")

	flag.Parse()
}
