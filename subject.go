package main

type Subject interface {
	register(o Observer)
	unregister(o Observer)
	notifyAll(event string)
}