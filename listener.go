package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func printMenu() {
	fmt.Print(`
	  ▄████  ▒█████   ██▀███   ▄▄▄     ▄▄▄█████▓
	██▒ ▀█▒▒██▒  ██▒▓██ ▒ ██▒▒████▄   ▓  ██▒ ▓▒
	▒██░▄▄▄░▒██░  ██▒▓██ ░▄█ ▒▒██  ▀█▄ ▒ ▓██░ ▒░
	░▓█  ██▓▒██   ██░▒██▀▀█▄  ░██▄▄▄▄██░ ▓██▓ ░ 
	░▒▓███▀▒░ ████▓▒░░██▓ ▒██▒ ▓█   ▓██▒ ▒██▒ ░ 
	░▒   ▒ ░ ▒░▒░▒░ ░ ▒▓ ░▒▓░ ▒▒   ▓▒█░ ▒ ░░   
	░   ░   ░ ▒ ▒░   ░▒ ░ ▒░  ▒   ▒▒ ░   ░    
	░ ░   ░ ░ ░ ░ ▒    ░░   ░   ░   ▒    ░      
		░     ░ ░     ░           ░  ░        
	`)
	fmt.Println("\nKommandoer:")
	fmt.Println("  safari <URL>           - åben link på safari")
	fmt.Println("  say <tekst>            - lad enheden sige noget")
	fmt.Println("  screencapture          - tag screenshot")
	fmt.Println("  volume <0-100>         - juster lydstyrke")
	fmt.Println("  killapp <appname>      - luk app")
	fmt.Println("  shutdown               - luk ned")
	fmt.Println("  sleep                  - dvale\n")
}

func main() {
	ln, err := net.Listen("tcp4", "127.0.0.1:1234")
	if err != nil {
		fmt.Println("err:", err)
		return
	}
	defer ln.Close()

	printMenu()

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("err:", err)
			continue
		}

		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()
		if strings.HasPrefix(input, "safari ") {
			link := strings.TrimPrefix(input, "safari ")
			conn.Write([]byte("safari:" + link))
			fmt.Println("Sent!")
		} else if strings.HasPrefix(input, "say ") {
			text := strings.TrimPrefix(input, "say ")
			conn.Write([]byte("say:" + text))
			fmt.Println("Sent!")
		} else if input == "screencapture" {
			conn.Write([]byte("screencapture"))
			fmt.Println("Sent!")
		} else if input == "sleep" {
			conn.Write([]byte("sleep"))
			fmt.Println("Sent!")
		} else if strings.HasPrefix(input, "volume ") {
			level := strings.TrimPrefix(input, "volume ")
			conn.Write([]byte("volume:" + level))
			fmt.Println("Sent!")
		} else if strings.HasPrefix(input, "killapp ") {
			appname := strings.TrimPrefix(input, "killapp ")
			conn.Write([]byte("killapp:" + appname))
			fmt.Println("Sent!")
		} else if input == "shutdown" {
			conn.Write([]byte("shutdown"))
			fmt.Println("Sent!")
		}
	}
}
