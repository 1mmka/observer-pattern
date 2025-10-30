package main

type Observer interface {
	update(serverName, event string)
	getID() string
}