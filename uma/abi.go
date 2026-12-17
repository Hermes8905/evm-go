package uma

const RequestPriceEventABI = `[
{"anonymous":false,"inputs":[
  {"indexed":true,"internalType":"address","name":"requester","type":"address"},
  {"indexed":false,"internalType":"bytes32","name":"identifier","type":"bytes32"},
  {"indexed":false,"internalType":"uint256","name":"timestamp","type":"uint256"},
  {"indexed":false,"internalType":"bytes","name":"ancillaryData","type":"bytes"},
  {"indexed":false,"internalType":"address","name":"currency","type":"address"},
  {"indexed":false,"internalType":"uint256","name":"reward","type":"uint256"},
  {"indexed":false,"internalType":"uint256","name":"finalFee","type":"uint256"}
],"name":"RequestPrice","type":"event"},
{"inputs":[],"name":"defaultProposerWhitelist","outputs":[{"internalType":"address","type":"address"}],"stateMutability":"view","type":"function"},
{"inputs":[{"internalType":"address","name":"requester","type":"address"},{"internalType":"bytes32","name":"identifier","type":"bytes32"},{"internalType":"bytes","name":"ancillaryData","type":"bytes"}],"name":"getProposerWhitelistWithEnforcementStatus","outputs":[{"internalType":"bool","name":"isEnforced","type":"bool"},{"internalType":"address[]","name":"allowedProposers","type":"address[]"}],"stateMutability":"view","type":"function"}
]`

const OptimisticOracleABI = `[
{"inputs":[{"internalType":"address","name":"requester","type":"address"},{"internalType":"bytes32","name":"identifier","type":"bytes32"},{"internalType":"uint256","name":"timestamp","type":"uint256"},{"internalType":"bytes","name":"ancillaryData","type":"bytes"}],"name":"getRequest","outputs":[{"components":[{"internalType":"address","name":"proposer","type":"address"},{"internalType":"address","name":"disputer","type":"address"},{"internalType":"address","name":"currency","type":"address"},{"internalType":"bool","name":"settled","type":"bool"},{"components":[{"internalType":"bool","name":"eventBased","type":"bool"},{"internalType":"bool","name":"refundOnDispute","type":"bool"},{"internalType":"bool","name":"callbackOnPriceProposed","type":"bool"},{"internalType":"bool","name":"callbackOnPriceDisputed","type":"bool"},{"internalType":"bool","name":"callbackOnPriceSettled","type":"bool"},{"internalType":"uint256","name":"bond","type":"uint256"},{"internalType":"uint256","name":"customLiveness","type":"uint256"}],"internalType":"struct RequestSettings","name":"requestSettings","type":"tuple"},{"internalType":"int256","name":"proposedPrice","type":"int256"},{"internalType":"int256","name":"resolvedPrice","type":"int256"},{"internalType":"uint256","name":"expirationTime","type":"uint256"},{"internalType":"uint256","name":"reward","type":"uint256"},{"internalType":"uint256","name":"finalFee","type":"uint256"}],"internalType":"struct Request","type":"tuple"}],"stateMutability":"view","type":"function"},
{"inputs":[{"internalType":"address","name":"requester","type":"address"},{"internalType":"bytes32","name":"identifier","type":"bytes32"},{"internalType":"uint256","name":"timestamp","type":"uint256"},{"internalType":"bytes","name":"ancillaryData","type":"bytes"},{"internalType":"int256","name":"proposedPrice","type":"int256"}],"name":"proposePrice","outputs":[{"internalType":"uint256","type":"uint256"}],"stateMutability":"nonpayable","type":"function"}
]`

const ERC20AllowanceABI = `[
{"inputs":[{"internalType":"address","name":"owner","type":"address"},{"internalType":"address","name":"spender","type":"address"}],"name":"allowance","outputs":[{"internalType":"uint256","type":"uint256"}],"stateMutability":"view","type":"function"},
{"inputs":[{"internalType":"address","name":"spender","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"approve","outputs":[{"internalType":"bool","type":"bool"}],"stateMutability":"nonpayable","type":"function"}
]`

const AdapterOracleABI = `[
{"inputs":[],"name":"optimisticOracle","outputs":[{"internalType":"address","type":"address"}],"stateMutability":"view","type":"function"}
]`
