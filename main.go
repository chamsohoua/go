package main

import (
	"a/broadcast"
	"a/core"
	"a/network"
	"a/rpc"
	"a/storage"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	port := flag.Int("port", 4001, "network port to listen on")
	rpcPort := flag.Int("rpc", 8080, "rpc (rest) port")
	walletPath := flag.String("wallet", "wallet.json", "path to wallet file")
	bootstrap := flag.String("bootstrap", "", "comma-separated multiaddrs to bootstrap (e.g. /ip4/1.2.3.4/tcp/4001/p2p/Qm...)")
	createWallet := flag.Bool("create-wallet", false, "create a new wallet and exit")
	flag.Parse()

	// Create wallet if requested
	if *createWallet {
		err := GenerateWallet(*walletPath)
		if err != nil {
			fmt.Println("Failed to generate wallet:", err)
			os.Exit(1)
		}
		fmt.Println("Wallet created at", *walletPath)
		return
	}

	// Load config
	cfg := core.LoadConfig()
	cfg.NetworkPort = *port
	cfg.RPCPort = *rpcPort
	cfg.WalletPath = *walletPath
	if *bootstrap != "" {
		cfg.BootstrapPeers = strings.Split(*bootstrap, ",")
	}
	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DBPath, 0755); err != nil {
		fmt.Println("Failed to create DB dir:", err)
		os.Exit(1)
	}

	// Load authority set (validators/peers)
	authSet, err := core.LoadAuthoritySet(cfg.WalletPath)
	if err != nil {
		fmt.Println("Failed to load authority set:", err)
		os.Exit(1)
	}

	// Storage layer
	db := storage.NewDB(cfg.DBPath)

	// Consensus engine
	consensus := core.NewConsensus(authSet)

	// Blockchain node
	node := core.NewNode(cfg, db, consensus)

	// Network (libp2p peer discovery)
	net := network.NewNetwork(cfg, authSet)
	net.Node = node
	net.Start()
	net.ConnectBootstrapPeers(cfg.BootstrapPeers)

	// Broadcast manager
	bc := broadcast.NewBroadcaster(net)
	bc.Start()

	// RPC server (REST API)
	rpcServer := rpc.NewServer(cfg, node)
	go rpcServer.Start()

	// Start node
	node.Start()

	// Block main goroutine forever
	select {}
}
