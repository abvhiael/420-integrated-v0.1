package zkstorage

import (
 "github.com/consensys/gnark/frontend"
 "github.com/consensys/gnark/std/hash/mimc"
)

const (
 Limbs = 128
 LimbBytes = 31
 ShardBytes = Limbs * LimbBytes
 rootDomain = 4207301
 responseDomain = 4207302
)

// ShardCircuit proves knowledge of EVERY byte of one fixed-size authenticated
// encrypted shard. It is not a sampled proof, nor a proof of physical location.
// Public inputs order is frozen; 256-bit identifiers are split into two
// big-endian 128-bit limbs, never reduced modulo the scalar field.
type ShardCircuit struct {
 Root frontend.Variable `gnark:",public"`
 ScopeHi frontend.Variable `gnark:",public"`
 ScopeLo frontend.Variable `gnark:",public"`
 ChallengeHi frontend.Variable `gnark:",public"`
 ChallengeLo frontend.Variable `gnark:",public"`
 Response frontend.Variable `gnark:",public"`
 Data [Limbs]frontend.Variable
}

func (c *ShardCircuit) Define(api frontend.API) error {
 for _,v:=range []frontend.Variable{c.ScopeHi,c.ScopeLo,c.ChallengeHi,c.ChallengeLo} {api.ToBinary(v,128)}
 api.AssertIsEqual(api.Mul(api.IsZero(c.ScopeHi),api.IsZero(c.ScopeLo)),0)
 api.AssertIsEqual(api.Mul(api.IsZero(c.ChallengeHi),api.IsZero(c.ChallengeLo)),0)
 root,err:=mimc.NewMiMC(api);if err!=nil{return err}
 response,err:=mimc.NewMiMC(api);if err!=nil{return err}
 root.Write(rootDomain,ShardBytes)
 response.Write(responseDomain,c.ScopeHi,c.ScopeLo,c.ChallengeHi,c.ChallengeLo,c.Root,ShardBytes)
 for _,v:=range c.Data {
  api.ToBinary(v,248)
  root.Write(v)
  response.Write(v)
 }
 api.AssertIsEqual(root.Sum(),c.Root)
 api.AssertIsEqual(response.Sum(),c.Response)
 return nil
}
