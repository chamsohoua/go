package core

type Config struct {
    DBPath      string
    NetworkPort int
    RPCPort     int
    WalletPath  string
    BootstrapPeers []string // multiaddrs for bootstrapping
}

func LoadConfig() *Config {
    return &Config{
        DBPath:         "data/db",
        NetworkPort:    4001,
        RPCPort:        8080,
        WalletPath:     "wallet.json",
        BootstrapPeers: []string{}, // fill with multiaddr strings as needed
    }
}