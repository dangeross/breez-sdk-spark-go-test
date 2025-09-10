package main

import (
	"log"
	"time"

	"github.com/breez/breez-sdk-spark-go/breez_sdk_spark"
)

type BreezListener struct{}

func (BreezListener) Log(l breez_sdk_spark.LogEntry) {
	if l.Level != "TRACE" {
		log.Print(l.Line)
	}
}

func (BreezListener) OnEvent(e breez_sdk_spark.SdkEvent) {
	log.Printf("%#v", e)
}

func main() {
	var loggerImpl breez_sdk_spark.Logger = BreezListener{}
	breez_sdk_spark.InitLogging(nil, &loggerImpl, nil)

	// Replace with your own mnemonic
	mnemonic := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	// Set your own API key
	apiKey := "<API KEY>"

	config := breez_sdk_spark.DefaultConfig(breez_sdk_spark.NetworkMainnet)
	config.ApiKey = &apiKey

	sdk, err := breez_sdk_spark.Connect(breez_sdk_spark.ConnectRequest{
		Config: config,
		Mnemonic: mnemonic,
		StorageDir: "./.data",
	})

	if sdkErr := err.(*breez_sdk_spark.SdkError); sdkErr != nil {
		log.Fatalf("Connect failed: %s", sdkErr.Error())
	}

	time.Sleep(30 * time.Second)

	info, err := sdk.GetInfo(breez_sdk_spark.GetInfoRequest{})

	if sdkErr := err.(*breez_sdk_spark.SdkError); sdkErr != nil {
		log.Fatalf("GetInfo failed: %#v", sdkErr.Error())
	}

	log.Print(info.BalanceSats)
}
