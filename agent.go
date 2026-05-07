package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		fmt.Println("err:", err)
		return
	}
	defer conn.Close()

	data := make([]byte, 512)
	for {
		n, err := conn.Read(data)
		if err != nil {
			if err != io.EOF {
				fmt.Println("err:", err)
			}
			return
		}

		command := string(data[:n])
		if strings.HasPrefix(command, "safari:") {
			link := strings.TrimPrefix(command, "safari:")
			exec.Command("open", "-a", "Safari", link).Run()
		} else if strings.HasPrefix(command, "say:") {
			text := strings.TrimPrefix(command, "say:")
			exec.Command("say", text).Run()
		} else if command == "screencapture" {
			os.MkdirAll("./screenshot", 0755)
			filename := fmt.Sprintf("./screenshot/screenshot_%d.png", time.Now().Unix())
			exec.Command("screencapture", "-x", "-t", "png", filename).Run()
		} else if command == "sleep" {
			exec.Command("pmset", "sleepnow").Run()
		} else if strings.HasPrefix(command, "volume:") {
			level := strings.TrimPrefix(command, "volume:")
			exec.Command("osascript", "-e", fmt.Sprintf("set volume output volume %s", level)).Run()
		} else if strings.HasPrefix(command, "killapp:") {
			appname := strings.TrimPrefix(command, "killapp:")
			exec.Command("killall", appname).Run()
		} else if command == "shutdown" {
			exec.Command("osascript", "-e", "tell application \"System Events\" to shut down").Run()
		}
	}
}
