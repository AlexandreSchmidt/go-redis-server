package handler

import (
	"fmt"
	"sync"

	"go-redis-server/internal/resp"
)

var Handlers = map[string]func([]resp.Value) resp.Value{
	"PING":    ping,
	"GET":     get,
	"SET":     set,
	"HGET":    hget,
	"HSET":    hset,
	"DEL":     del,
	"COMMAND": command,
}

var SETs = map[string]string{}
var HSETs = map[string]map[string]string{}

var SETsMu = sync.RWMutex{}
var HSETsMu = sync.RWMutex{}

func set(args []resp.Value) resp.Value {
	if len(args) != 2 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'set' command"}
	}

	key := args[0].Bulk
	value := args[1].Bulk

	SETsMu.Lock()

	SETs[key] = value

	SETsMu.Unlock()

	return resp.Value{Typ: "string", Str: "OK"}
}

func get(args []resp.Value) resp.Value {
	if len(args) != 1 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'get' command"}
	}

	SETsMu.Lock()
	key := args[0].Bulk
	value, ok := SETs[key]
	SETsMu.Unlock()

	if !ok {
		return resp.Value{Typ: "null"}

	}

	return resp.Value{Typ: "bulk", Bulk: value}
}
func hset(args []resp.Value) resp.Value {
	if len(args) != 3 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'hset' command"}
	}

	hash := args[0].Bulk
	key := args[1].Bulk
	value := args[2].Bulk

	HSETsMu.Lock()

	if _, ok := HSETs[hash]; !ok {
		HSETs[hash] = map[string]string{}
	}

	HSETs[hash][key] = value
	HSETsMu.Unlock()

	return resp.Value{Typ: "string", Str: "OK"}

}
func hget(args []resp.Value) resp.Value {
	if len(args) != 2 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'hget' command"}
	}

	hash := args[0].Bulk
	key := args[1].Bulk

	HSETsMu.Lock()
	value, ok := HSETs[hash][key]

	HSETsMu.Unlock()

	if !ok {
		return resp.Value{Typ: "null"}
	}

	return resp.Value{Typ: "bulk", Bulk: value}
}

func del(args []resp.Value) resp.Value {
	if len(args) < 1 {
		return resp.Value{Typ: "error", Str: "ERR wrong number of arguments for 'del' command"}
	}

	count := 0
	SETsMu.Lock()

	for i := range args {
		key := args[i].Bulk

		_, ok := SETs[key]
		if ok {
			count++
			delete(SETs, key)
		}
	}
	SETsMu.Unlock()

	return resp.Value{Typ: "string", Str: fmt.Sprintf("(integer) %d", count)}

}
func ping(args []resp.Value) resp.Value {
	if len(args) == 0 {
		return resp.Value{Typ: "string", Str: "PONG"}
	}
	return resp.Value{Typ: "string", Str: args[0].Bulk}
}

func command(args []resp.Value) resp.Value {
	return resp.Value{Typ: "string", Str: "OK"}
}
