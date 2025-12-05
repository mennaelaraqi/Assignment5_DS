package main

// MessageArgs: sent data
type MessageArgs struct {
	SenderID int
	Name     string
	Content  string
}

// JoinReply: the reply when join
type JoinReply struct {
	ID int
}
