package details

import (

	"net"
	"os"
)
var Details = map[string]any{
	"name":    "Go Web Server",
	"version": "1.0.0",
	"features": []string{
		"Routing with Gorilla Mux",
		"JSON responses",
		"Health checks",
	},
}

func GetHostname() (string, error) {
	hostname, err := os.Hostname()
	 return  hostname, err
}

func GetIp() (net.IP, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP, nil
}