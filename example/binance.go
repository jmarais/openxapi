package example

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/openxapi/binance-go/rest/spot"
)

type BinanceSAWithdrawQuestionnaire struct {
	IsAddressOwner int    `json:"isAddressOwner"`           // 1 = self, 2 = another beneficiary
	BnfType        int    `json:"bnfType"`                  // 0 = Individual, 1 = Corporate
	BnfName        string `json:"bnfName,omitempty"`        // Required if BnfType = 0
	Country        string `json:"country,omitempty"`        // ISO 3166-1 alpha-2, e.g. "za"
	BnfCorpName    string `json:"bnfCorpName,omitempty"`    // Required if BnfType = 1
	BnfCorpCountry string `json:"bnfCorpCountry,omitempty"` // Required if BnfType = 1
	SendTo         int    `json:"sendTo"`                   // 1 = private wallet, 2 = VASP
	Vasp           string `json:"vasp,omitempty"`           // Required if SendTo = 2
	VaspName       string `json:"vaspName,omitempty"`       // Required if Vasp == "others"
	Declaration    bool   `json:"declaration"`              // Required if IsAddressOwner = 2
}

const (
	testAddr       = "testaddr"
	testLabel      = "testlabel"
	testNetwork    = "BTC"
	testAmount     = "10"
	testTransferID = "testID"
	testCoin       = "testCoin"
)

var transferToValrQuestionnaire = BinanceSAWithdrawQuestionnaire{
	IsAddressOwner: 1,
	SendTo:         2,
	Vasp:           "VASP",
	VaspName:       "VASP",
	Declaration:    true,
}

func TryRequest(ctx context.Context, apiKey, apiSecret string) error {
	cfg := spot.NewConfiguration()
	cfg.Debug = true
	client := spot.NewAPIClient(cfg)

	auth := spot.NewAuth(apiKey)
	auth.SetSecretKey(apiSecret)
	ctx, err := auth.ContextWithValue(ctx)
	if err != nil {
		return err
	}

	questionnaireValue, err := json.Marshal(transferToValrQuestionnaire)
	if err != nil {
		return err
	}
	fmt.Println("questionnaireValue: ", string(questionnaireValue))

	resp, httpResp, err := client.WalletAPI.CreateLocalentityWithdrawApplyV1(ctx).
		Coin(testCoin).
		WithdrawOrderId(testTransferID).
		Network(testNetwork).
		Address(testAddr).
		Amount(testAmount).
		Name(testLabel).
		Questionnaire(string(questionnaireValue)).
		Timestamp(time.Now().UnixMilli()).
		Execute()

	if err != nil {
		httpBody := []byte{}
		if httpResp != nil {
			httpBody, _ = io.ReadAll(httpResp.Body)
		}
		fmt.Println("error response: ", string(httpBody))
		return fmt.Errorf("failed")
	}
	fmt.Println("done")
	fmt.Printf("response: %#v\n", resp)
	return nil
}
