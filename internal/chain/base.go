package chain

type BaseConfig struct {
	MainnetRPC string
	TestnetRPC string
	USDCMain   string
	USDCMock   string
}

func DefaultBaseConfig() *BaseConfig {
	return &BaseConfig{
		MainnetRPC: "wss://base-mainnet.g.alchemy.com/v2/C1QGb_PXpc3JNNHYHSm8WjDh5pe_cq_d",
		TestnetRPC: "wss://base-sepolia.g.alchemy.com/v2/C1QGb_PXpc3JNNHYHSm8WjDh5pe_cq_d",
		USDCMain:   "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
		USDCMock:   "0x6B175474E89094C44Da98b954EedeAC495271d0F",
	}
}
