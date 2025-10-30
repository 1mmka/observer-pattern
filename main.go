package main


func main () {
	server := NewGameServer("WarZone")

	player1 := &Player{id: "01"}
	player2 := &Player{id: "02"}
	player3 := &Player{id: "03"}

	server.register(player1)
	server.register(player2)
	server.register(player3)

	server.notifyAll("new match in 'CONFLICT - MAP' starting in 60 seconds!")

	server.unregister(player2)

	server.notifyAll("new map 'CONFLICT STORM' available now")
}