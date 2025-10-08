package chain

type TokenInfo struct {
	Name    string
	Address string
	Decimals int
}

func BaseTokens(cfg *BaseConfig, isTestnet bool) map[string]TokenInfo {
	if isTestnet {
		return map[string]TokenInfo{
			"USDC": {Name: "USDC", Address: cfg.USDCMock, Decimals: 6},
		}
	}
	return map[string]TokenInfo{
		"USDC": {Name: "USDC", Address: cfg.USDCMain, Decimals: 6},
	}
}
