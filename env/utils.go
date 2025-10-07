package env

import "os"

func GetNodeID() string {
	if v := os.Getenv("NODE_ID"); v != "" {
		return v
	}
	hostname, _ := os.Hostname()
	return hostname
}
