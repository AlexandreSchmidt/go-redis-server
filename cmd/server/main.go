package main

import (
	"fmt"
	"net"
	"strings"

	"go-redis-server/internal/aof"
	"go-redis-server/internal/handler"
	"go-redis-server/internal/resp"
)

func main() {
	listener, err := net.Listen("tcp", ":6379")

	if err != nil {
		//TODO: handle this with a better log information
		fmt.Println(err)
		return
	}
	fmt.Println("Server successfully started at", listener.Addr())

	// load aof key/value from file storage and set in memory
	aofInstance, err := aof.NewAof("database.aof")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aofInstance.Close()

	aofInstance.Read(func(value resp.Value) {
		command := strings.ToUpper(value.Array[0].Bulk)
		args := value.Array[1:]
		handlerFunc, ok := handler.Handlers[command]

		if !ok {
			fmt.Println("Invalid command: ", command)
			return
		}

		handlerFunc(args)
	})

	connection, err := listener.Accept()

	if err != nil {
		fmt.Println(err)
		return
	}

	defer connection.Close()

	for {

		respReader := resp.NewResp(connection)

		value, err := respReader.Read()

		if err != nil {
			fmt.Println(err)
			return
		}

		if value.Typ != "array" {
			fmt.Println("Invalid request, expected array")
			continue
		}

		if len(value.Array) == 0 {
			fmt.Println("Invalid request, expected array length > 0")
			continue
		}

		command := strings.ToUpper(value.Array[0].Bulk)
		args := value.Array[1:]

		writer := resp.NewWriter(connection)

		handlerFunc, ok := handler.Handlers[command]

		if !ok {
			writer.Write(resp.Value{Typ: "string", Str: ""})
			continue
		}

		if command == "SET" || command == "HSET" || command == "DEL" {
			aofInstance.Write(value)
		}

		result := handlerFunc(args)
		writer.Write(result)

	}

}
