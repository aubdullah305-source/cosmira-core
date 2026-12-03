package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/aubdullah305-source/cosmira-core/native/chain"
)

func main() {
	file := flag.String("db", "cosmira-chain.json", "chain database file")
	action := flag.String("action", "status", "init, mine, or status")
	payload := flag.String("data", "COSMIRA native-chain prototype block", "block payload for mine")
	flag.Parse()

	var c *chain.Chain
	raw, err := os.ReadFile(*file)
	if err == nil {
		if err = json.Unmarshal(raw, &c); err != nil { fatal(err) }
	} else if !os.IsNotExist(err) { fatal(err) }

	switch *action {
	case "init":
		if c != nil { fatal(fmt.Errorf("database already exists; refusing to overwrite")) }
		c, err = chain.New(); if err != nil { fatal(err) }
		save(*file, c)
		fmt.Printf("Initialized COSMIRA native-chain genesis: %s\n", c.Tip().Hash)
	case "mine":
		if c == nil { fatal(fmt.Errorf("chain database missing; run -action init first")) }
		if err = c.Validate(); err != nil { fatal(err) }
		b, e := c.Add(*payload, time.Now()); if e != nil { fatal(e) }
		save(*file, c)
		fmt.Printf("Mined prototype block %d: %s\n", b.Height, b.Hash)
	case "status":
		if c == nil { fmt.Println("COSMIRA chain not initialized"); return }
		if err = c.Validate(); err != nil { fatal(err) }
		fmt.Printf("Network: %s\nTicker: %s\nHeight: %d\nTip: %s\n", chain.NetworkName, chain.Ticker, c.Tip().Height, c.Tip().Hash)
		fmt.Println("WARNING: prototype chain only; no CMR balances or transfers exist.")
	default:
		fatal(fmt.Errorf("unknown action %q", *action))
	}
}

func save(path string, c *chain.Chain) {
	data, err := json.MarshalIndent(c, "", "  "); if err != nil { fatal(err) }
	tmp := path+".tmp"
	if err = os.WriteFile(tmp, data, 0600); err != nil { fatal(err) }
	if err = os.Rename(tmp, path); err != nil { fatal(err) }
}
func fatal(err error) { fmt.Fprintln(os.Stderr, "cosmira-node:", err); os.Exit(1) }
