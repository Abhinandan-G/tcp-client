package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main(){
	fmt.Println("TCP client started")
	fmt.Println("Enter the address :")

	var address string

	fmt.Scan(&address)

	fmt.Println("Connecting to :",address)

	conn, err := net.Dial("tcp",address)

	if err!=nil {
		fmt.Println("Error while connecting to the address",address,"with TCP")
		os.Exit(1)
	}

	var input string

	server := bufio.NewReader(conn)

	for{
		fmt.Printf("Enter the message\n")
		fmt.Scan(&input)

		if input == "exit" || input =="exit\n" {
			break
		}

		input = input + "\n"

		fmt.Println("Sending input to the server")

		conn.Write([]byte(input))

		response, err := server.ReadString('\n')

		if err!=nil {
			fmt.Println("Error while recieving response from the server",err)
			continue
		}

		fmt.Println("Response from the server",response)
	}

	fmt.Println("Closing the connection and exiting the program")

	conn.Close();

	os.Exit(0)
}