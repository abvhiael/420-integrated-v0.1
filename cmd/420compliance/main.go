package main

import (
 "context"
 "flag"
 "fmt"
 "os"
 "os/signal"
 "syscall"
 "time"

 c "github.com/420integrated/420-integrated/services/complianceauth"
)

func main(){os.Exit(run())}
func run()int{
 config:=flag.String("config","","absolute path to runtime configuration")
 check:=flag.Bool("check-config",false,"validate configuration and operational dependencies without listening")
 probe:=flag.String("probe","","local certificate-verified health probe: live or ready")
 probeCA:=flag.String("probe-ca","","absolute trust anchor for TLS health probe")
 flag.Parse()
 if *config==""||flag.NArg()!=0{fmt.Fprintln(os.Stderr,"420Compliance: configuration path required");return 2}
 cfg,e:=c.LoadR03Config(*config);if e!=nil{fmt.Fprintln(os.Stderr,"420Compliance: invalid configuration");return 2}
 if *probe!=""{if *check||c.R14Probe(cfg,*probe,*probeCA)!=nil{fmt.Fprintln(os.Stderr,"420Compliance: health probe failed");return 1};return 0}
 if *probeCA!=""{return 2}
 if cfg.Mode=="operational"&&!c.R11StrictPostgres{fmt.Fprintln(os.Stderr,"420Compliance: operational mode requires the strict PostgreSQL build");return 1}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 startup,cancel:=context.WithTimeout(ctx,45*time.Second)
 runtime,e:=c.OpenR03Runtime(startup,cfg);cancel()
 if e!=nil{fmt.Fprintln(os.Stderr,"420Compliance: startup dependencies unavailable");return 1}
 defer runtime.Close()
 if *check{fmt.Println("420Compliance: configuration and startup dependency checks passed; release permission not inferred");return 0}
 fmt.Println("420Compliance: starting",cfg.Mode)
 if e=runtime.Run(ctx);e!=nil{fmt.Fprintln(os.Stderr,"420Compliance: runtime stopped with error");return 1}
 return 0
}
