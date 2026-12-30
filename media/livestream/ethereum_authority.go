package livestream

import (
	"context"
 "crypto/sha256"
 "fmt"
 "strconv"
 "time"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/420integrated/420-integrated/media/node/ethadapter"
)

var ErrMalformedStreamState = errors.New("420media livestream: malformed canonical stream state")

type EthereumStreamAuthority struct {
	rpc      ethadapter.RPC
	registry string
	selector string
 chainID uint64
 genesisHash string
 codeHash [32]byte
}

func NewEthereumStreamAuthority(rpc ethadapter.RPC, registry, streamsSelector string) (*EthereumStreamAuthority, error) {
	if rpc == nil || !validHex(registry, 20) || !validHex(streamsSelector, 4) {
		return nil, ErrInvalidRequest
	}
	return &EthereumStreamAuthority{
		rpc: rpc, registry: strings.ToLower(registry), selector: strings.ToLower(streamsSelector),
	}, nil
}

// NewPinnedStreamAuthority binds browser broadcasting to the operator's
// configured canonical network, genesis, and exact deployed registry code.
func NewPinnedStreamAuthority(rpc ethadapter.RPC, registry, selector string, chain uint64, genesis string, codeHash [32]byte)(*EthereumStreamAuthority,error){
 a,e:=NewEthereumStreamAuthority(rpc,registry,selector);if e!=nil||chain==0||!validHex(genesis,32)||codeHash==([32]byte{}){return nil,ErrInvalidRequest}
 a.chainID=chain;a.genesisHash=strings.ToLower(genesis);a.codeHash=codeHash;return a,nil
}
func (a *EthereumStreamAuthority) Snapshot(ctx context.Context, streamID [32]byte) (StreamSnapshot, error) {
	if streamID == ([32]byte{}) {
		return StreamSnapshot{}, ErrInvalidRequest
	}
	var block any="latest"
 if a.chainID!=0{
  var chain string
  if e:=a.rpc.Call(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=fmt.Sprintf("0x%x",a.chainID){return StreamSnapshot{},ErrMalformedStreamState}
  var genesis struct{Hash string}
  if e:=a.rpc.Call(ctx,"eth_getBlockByNumber",[]any{"0x0",false},&genesis);e!=nil||!strings.EqualFold(genesis.Hash,a.genesisHash){return StreamSnapshot{},ErrMalformedStreamState}
  var head struct{Hash,Number,Timestamp string}
  if e:=a.rpc.Call(ctx,"eth_getBlockByNumber",[]any{"latest",false},&head);e!=nil||!validHex(head.Hash,32)||head.Number==""{return StreamSnapshot{},ErrMalformedStreamState}
  stamp,e:=strconv.ParseUint(strings.TrimPrefix(head.Timestamp,"0x"),16,64);now:=time.Now().Unix()
  if e!=nil||stamp>uint64(now+60)||stamp<uint64(now-300){return StreamSnapshot{},ErrMalformedStreamState}
  block=map[string]any{"blockHash":head.Hash,"requireCanonical":true}
  var code string
  if e:=a.rpc.Call(ctx,"eth_getCode",[]any{a.registry,block},&code);e!=nil||!strings.HasPrefix(code,"0x"){return StreamSnapshot{},ErrMalformedStreamState}
  raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0||sha256.Sum256(raw)!=a.codeHash{return StreamSnapshot{},ErrMalformedStreamState}
 }
 data := a.selector + hex.EncodeToString(streamID[:])
	var raw string
	if err := a.rpc.Call(ctx, "eth_call", []any{
		map[string]any{"to": a.registry, "data": data},
		block,
	}, &raw); err != nil {
		return StreamSnapshot{}, err
	}
	words, err := streamWords(raw)
	if err != nil || len(words) != 8 {
		return StreamSnapshot{}, ErrMalformedStreamState
	}
	exists, err := streamBool(words[7])
	if err != nil || !exists {
		return StreamSnapshot{}, ErrMalformedStreamState
	}
	state, err := streamUint(words[6])
	if err != nil || state < 1 || state > 4 {
		return StreamSnapshot{}, ErrMalformedStreamState
	}
	controller := "0x" + hex.EncodeToString(words[0][12:])
	if controller == "0x0000000000000000000000000000000000000000" {
		return StreamSnapshot{}, ErrMalformedStreamState
	}
	return StreamSnapshot{Controller: controller, Retired: state == 4, Live: state == 2}, nil
}

func validHex(v string, bytes int) bool {
	if !strings.HasPrefix(v, "0x") || len(v) != 2+bytes*2 {
		return false
	}
	_, err := hex.DecodeString(v[2:])
	return err == nil
}

func streamWords(raw string) ([][32]byte, error) {
	if !strings.HasPrefix(raw, "0x") || (len(raw)-2)%64 != 0 {
		return nil, ErrMalformedStreamState
	}
	b, err := hex.DecodeString(raw[2:])
	if err != nil {
		return nil, ErrMalformedStreamState
	}
	words := make([][32]byte, len(b)/32)
	for i := range words {
		copy(words[i][:], b[i*32:(i+1)*32])
	}
	return words, nil
}

func streamUint(word [32]byte) (uint64, error) {
	for _, b := range word[:24] {
		if b != 0 {
			return 0, ErrMalformedStreamState
		}
	}
	var n uint64
	for _, b := range word[24:] {
		n = n<<8 | uint64(b)
	}
	return n, nil
}

func streamBool(word [32]byte) (bool, error) {
	n, err := streamUint(word)
	if err != nil || n > 1 {
		return false, ErrMalformedStreamState
	}
	return n == 1, nil
}

var _ StreamAuthority = (*EthereumStreamAuthority)(nil)
