package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
)


type ChatMessage struct {
	Sender  string `json:"sender"`
	Content string `json:"content"`
}


var (
	clients   = make(map[*websocket.Conn]bool) // Keeps track of connected React UIs
	wsTopic   *pubsub.Topic                    // The P2P chat room
	localPeer string                           // Your node's ID
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}


func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("❌ WebSocket Upgrade Error:", err)
		return
	}
	defer ws.Close()

	clients[ws] = true
	fmt.Println("\n💻 Frontend UI connected via WebSocket!")

	
	for {
		var msg ChatMessage
		err := ws.ReadJSON(&msg)
		if err != nil {
			fmt.Println("\n💻 Frontend UI disconnected.")
			delete(clients, ws)
			break
		}

		
		msg.Sender = localPeer
		msgBytes, _ := json.Marshal(msg)

		if wsTopic != nil {
			wsTopic.Publish(context.Background(), msgBytes)
		}
	}
}


func pushToUI(msg ChatMessage) {
	for client := range clients {
		err := client.WriteJSON(msg)
		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}
}

type discoveryNotifee struct{ h host.Host }

func (n *discoveryNotifee) HandlePeerFound(pi peer.AddrInfo) {
	fmt.Printf("\n🔍 Discovered peer: %s\n> ", pi.ID.ShortString())
	n.h.Connect(context.Background(), pi)
}

func main() {
	ctx := context.Background()

	
	node, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"))
	if err != nil {
		log.Fatal(err)
	}
	defer node.Close()
	localPeer = node.ID().ShortString()

	fmt.Println("🟢 CloseChat Node Started! ID:", localPeer)

	
	ps, err := pubsub.NewGossipSub(ctx, node)
	if err != nil {
		log.Fatal(err)
	}

	wsTopic, err = ps.Join("CloseChat-Emergency-Room-1")
	if err != nil {
		log.Fatal(err)
	}

	sub, err := wsTopic.Subscribe()
	if err != nil {
		log.Fatal(err)
	}

	
	notifee := &discoveryNotifee{h: node}
	mdnsService := mdns.NewMdnsService(node, "_closechat._udp", notifee)
	mdnsService.Start()
	defer mdnsService.Close()

	// 4. Start the WebSocket Web Server on port 8080
	go func() {
		http.HandleFunc("/ws", handleWebSocket)
		fmt.Println("🌐 WebSocket Server running at ws://localhost:8080/ws")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	// 5. Listen for messages from the P2P Network
	go func() {
		for {
			msg, err := sub.Next(ctx)
			if err != nil || msg.ReceivedFrom == node.ID() {
				continue
			}

			// Parse the incoming JSON message
			var incomingMsg ChatMessage
			if err := json.Unmarshal(msg.Data, &incomingMsg); err != nil {
				continue // Ignore improperly formatted messages
			}

			fmt.Printf("\n[Peer %s]: %s\n> ", incomingMsg.Sender, incomingMsg.Content)

			// INSTANTLY push this received message to the React UI!
			pushToUI(incomingMsg)
		}
	}()

	// 6. Terminal Input (for testing)
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input != "" {
			// Format as JSON and publish
			myMsg := ChatMessage{Sender: localPeer, Content: input}
			msgBytes, _ := json.Marshal(myMsg)
			wsTopic.Publish(ctx, msgBytes)

			// Show our own message on our UI as well
			pushToUI(myMsg)
		}
	}
}
