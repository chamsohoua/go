package block

type Block struct {
	ID        [32]byte `json:"id"`
	Data      []byte   `json:"data"`
	Proposer  string   `json:"proposer"`
	Signature []byte   `json:"signature"`
	PrevID    [32]byte `json:"prev_id"`
}
