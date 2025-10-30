package main

import "fmt"

type Player struct {
	id string
}

func (p *Player) update(serverName, event string) {
	fmt.Printf("player %s received update from '%s': %s\n", p.id, serverName, event)
}

func (p *Player) getID() string {
	return p.id
}