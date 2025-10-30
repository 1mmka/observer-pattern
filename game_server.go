package main

type GameServer struct {
	observers []Observer
	name string
}

func NewGameServer(name string) *GameServer {
	return &GameServer{
		name: name,
	}
}

func (g *GameServer) register(o Observer) {
	g.observers = append(g.observers, o)
}

func (g *GameServer) notifyAll(event string) {
	for _, observer := range g.observers {
		observer.update(g.name, event)
	}
}

func (g *GameServer) unregister(o Observer) {
	g.observers = removeObserver(g.observers, o)
}

func removeObserver(observerList []Observer, observerToRemove Observer) []Observer {
	observerListLen := len(observerList)
	for index, observer := range observerList {
		if observer.getID() == observerToRemove.getID() {
			observerList[observerListLen-1], observerList[index] = observerList[index], observerList[observerListLen-1]
			return observerList[0:observerListLen-1]
		}
	}
	return observerList
}