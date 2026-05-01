# ग्रेसस श्वेतपत्र

संस्करण: रिपॉज़िटरी के अनुरूप ड्राफ्ट  
स्थिति: फ़ेज़ 0 की लागू क्षमताओं और रोडमैप में परिभाषित आगामी चरणों वाला बूटस्ट्रैप प्रोटोटाइप  
अद्यतन: 2026-04-19

## सारांश

Gressus एक Go-आधारित ब्लॉकचेन प्रोटोटाइप है, जिसे deterministic state transitions, template-based smart contracts और एक on-chain audit layer के आधार पर बनाया गया है, जो contract publication को deployment से पहले नियंत्रित करती है। एक general-purpose virtual machine उपलब्ध कराने के बजाय, Gressus execution को explicit contract templates तक सीमित करता है, जिनके exact template hash को पहले registered audit validators द्वारा approve किया जाना आवश्यक है। इससे execution surface संकीर्ण होती है, replay और validation सरल होते हैं, और contract publication स्वयं ledger का हिस्सा बन जाती है।

वर्तमान repository पहले से एक सार्थक end-to-end flow लागू करती है: genesis minting, block mining, transaction validation, Merkle roots, `state_root` commitments, deterministic contract deployment और calls, stake और KYC metadata के साथ audit-validator registration, audited template approval, post-approval challenges, validator slashing, CLI execution, और native support उपलब्ध होने पर MDBX-backed persistence। यह श्वेतपत्र इस लागू core का विस्तार से वर्णन करता है और इसे roadmap में मौजूद अभी-अनलागू भविष्य के कार्यों से स्पष्ट रूप से अलग करता है।

## स्थिति और दायरा

यह दस्तावेज़ जानबूझकर repository की वर्तमान वास्तविक स्थिति के साथ संरेखित है।

| क्षेत्र | वर्तमान स्थिति |
| --- | --- |
| DDD-उन्मुख ledger core | लागू |
| Block mining और validation | लागू |
| Merkle-root और state-root commitments | लागू |
| Template-based smart contracts | लागू |
| Built-in `escrow` template | लागू |
| On-chain contract audit workflow | लागू |
| Challenge, revocation और slashing | लागू |
| MDBX persistence adapter | लागू |
| CLI bootstrap demo | लागू |
| Ed25519 signatures | नियोजित |
| Nonce आधारित replay protection | नियोजित |
| Stable public canonical serialization contract | नियोजित |
| Read-only RPC API | नियोजित |
| Mempool और node process integration | नियोजित |
| Peer-to-peer networking | नियोजित |
| Consensus interface और fork-choice rules | नियोजित |
| Release hardening और SBOM/checksum pipeline | नियोजित |

## समस्या कथन

कई ब्लॉकचेन सिस्टम पहले unrestricted programmability को प्राथमिकता देते हैं और बाद में सुरक्षा वापस लाने की कोशिश करते हैं। इस तरह का tradeoff replay complexity बढ़ाता है, validation surface विस्तृत करता है, और consensus-critical execution पर तर्क करना कठिन बनाता है।

Gressus एक अलग दृष्टिकोण अपनाता है:

- unrestricted programmability की जगह deterministic execution को प्राथमिकता दी जाती है
- contract publication को explicit on-chain audit approvals द्वारा नियंत्रित किया जाता है
- protocol state को genesis से आसानी से replay किया जा सकना चाहिए
- domain rules को साफ core model में रहना चाहिए, adapters में नहीं
- storage और delivery concerns बदले जा सकने योग्य रहने चाहिए

परिणामस्वरूप एक अधिक सीमित लेकिन अधिक auditable system बनता है: contract execution templates पर आधारित है, approval किसी specific template hash से जुड़ी है, और approved templates को unsafe सिद्ध होने पर challenge और revoke किया जा सकता है।

## डिज़ाइन सिद्धांत

### 1. Flexibility से पहले Determinism

Consensus-critical behavior को transaction stream से replay किया जा सकना चाहिए। इसलिए Gressus general-purpose VM के बजाय explicit state transitions और template handlers को प्राथमिकता देता है।

### 2. Publication से पहले Auditability

Smart contracts को बिना prior approval सीधे publish नहीं किया जाता। किसी template को पहले एक on-chain audit process से गुजरना होता है, जो concrete template hash और policy version से जुड़ा रहता है।

### 3. छोटा Trusted Surface

सिस्टम ambiguous execution semantics से बचने की कोशिश करता है। Transactions, blocks, contract state, audit records और approvals सभी domain में स्पष्ट रूप से modeled हैं।

### 4. Domain-Driven संरचना

Core ledger को एक bounded context के रूप में व्यवस्थित किया गया है। Application orchestration, CLI delivery और persistence को model से अलग परतों में रखा गया है।

### 5. Portable लेकिन Evolving Runtime

एक ही application portable mode में in-memory repository के साथ या native tooling उपलब्ध होने पर MDBX के साथ चल सकती है। इससे development आसान होता है और architecture किसी अस्थायी storage choice पर स्थिर नहीं हो जाती।

## सिस्टम अवलोकन

उच्च स्तर पर Gressus इस प्रकार काम करता है:

1. Transactions को explicit domain objects के रूप में बनाया और validate किया जाता है।
2. Transactions को blocks में समूहित किया जाता है।
3. प्रत्येक block transaction integrity के लिए Merkle root और post-execution deterministic state के लिए `state_root` commit करता है।
4. Chain validation genesis से ledger को replay करती है, transactions को re-execute करती है, हर block का state root recompute करती है और किसी भी mismatch को reject करती है।
5. Smart contract deployment तभी अनुमति पाता है जब referenced template hash को on-chain audit subsystem पहले से approve कर चुका हो।
6. Approved templates को बाद में challenge किया जा सकता है; sustained challenge approval को revoke करता है और original approvers को slash करता है।

इससे सुरक्षा की दो परतें बनती हैं:

- chained blocks, hashes, Merkle roots और state roots के माध्यम से data integrity
- audit approval, challenge और revocation के माध्यम से publication integrity

## आर्किटेक्चर

Gressus एक lightweight DDD system के रूप में structured है, जिसमें वर्तमान में एक ही bounded context है: `ledger`.

### Domain Layer

`internal/domain/ledger`

यह protocol core है। इसमें शामिल हैं:

- `Transaction`, `Block` और `Contract` जैसी entities
- `Chain` aggregate root
- `Address`, `AssetSymbol`, `Hash` और `TransactionType` जैसे value objects
- deterministic state-transition engine
- contract execution rules
- audit-validator, audit-request और challenge rules

### Application Layer

`internal/application/bootstrap`

यह layer demo use case को orchestrate करती है। यह genesis से audited approval और contract execution तक full demo chain बनाती है, बिना domain rules को application service में embed किए।

### Infrastructure Layer

`internal/infrastructure/persistence/mdbxstore`

यह layer `Chain` aggregate के लिए MDBX-backed persistence देती है। इसे domain से बाहर रखा गया है ताकि storage concerns protocol behavior में न घुलें।

### Delivery Layer

`cmd/gressus`

CLI वर्तमान में primary adapter है। यह repository खोलती है, demo chain को load या build करती है, validate करती है और chain को JSON के रूप में print करती है।

## Ledger Model

### Addresses और Assets

वर्तमान प्रोटोटाइप normalized string addresses और uppercase asset symbols का उपयोग करता है। Phase 0 के लिए इसे जानबूझकर सरल रखा गया है। रोडमैप में richer address और identity modeling का उल्लेख पहले से है।

### Transactions

Transaction model explicit और typed है। वर्तमान implementation निम्न transaction types को support करती है:

| Transaction type | उद्देश्य |
| --- | --- |
| `transfer` | एक address से दूसरे address तक asset balance ले जाना |
| `mint` | asset balance बनाना |
| `burn` | asset balance नष्ट करना |
| `contract_deploy` | approved template से contract instance deploy करना |
| `contract_call` | existing contract पर method execute करना |
| `audit_validator_register` | GRS stake और metadata के साथ audit validator register करना |
| `contract_audit_request` | template hash और policy version के लिए audit request खोलना |
| `contract_audit_attestation` | audit validator की approval या rejection रिकॉर्ड करना |
| `contract_audit_challenge` | पहले से approved template को challenge करना |
| `contract_audit_challenge_attestation` | challenge की approval या rejection रिकॉर्ड करना |

Transaction IDs mutable metadata से नहीं बल्कि transaction payload से derive होते हैं। वर्तमान implementation में यह normalized JSON payload को hash करके किया जाता है। Roadmap canonical serialization को एक stable public contract बनाने की योजना रखता है।

### Blocks

हर block में यह शामिल होता है:

- `index`
- `timestamp`
- ordered `transactions`
- `state_root`
- `merkle_root`
- `previous_hash`
- `nonce`
- `hash`

वर्तमान bootstrap consensus rule एक सरल proof-of-work है: block hash configured difficulty के बराबर leading zero hexadecimal characters से शुरू होना चाहिए। यह prototype के लिए integrity gate देता है, लेकिन अभी full network consensus system नहीं है।

### Chain

`Chain` aggregate इन बातों के लिए ज़िम्मेदार है:

- genesis block बनाना
- नए blocks mine करना
- पूरी chain validate करना
- state transitions replay करना
- committed state से balances, contracts, validators, audit requests, approvals और challenges resolve करना

## Deterministic State Model

Gressus की सबसे महत्वपूर्ण विशेषताओं में से एक यह है कि execution state-root committed है।

Internal state snapshot निम्न चीज़ों को track करता है:

- balances
- deployed contracts
- registered audit validators
- audit requests
- audit challenges
- approved templates

किसी block की transactions apply करने के बाद, system उस state का canonical view serialize करता है और उसे `state_root` में hash करता है। Validation के दौरान chain को block-by-block replay किया जाता है और हर `state_root` को फिर से compute किया जाता है। यदि transaction payload, state transition या contract outcome में कोई अंतर होता है, validation विफल हो जाती है।

संकल्पनात्मक रूप से:

- `tx_id = sha256(normalized_transaction_payload)`
- `merkle_root = Merkle(tx_id...)`
- `state_root = sha256(normalized_state_snapshot)`
- `block_hash = sha256(normalized_block_payload)`

वर्तमान implementation में ये normalized payloads structured JSON के रूप में encode किए जाते हैं, जहां ज़रूरत पड़ने पर deterministic sorting rules लागू किए जाते हैं, जैसे contract parameters, contract state, approver lists और stored state records।

## Smart Contract Model

### Template-Based Contracts क्यों

Gressus वर्तमान में arbitrary bytecode या general scripting languages execute नहीं करता। इसके बजाय contract deployment और execution built-in template handlers के माध्यम से होती है। इसके कई लाभ हैं:

- execution logic explicit और reviewable रहती है
- replay deterministic रहता है
- validation cost पर तर्क करना आसान रहता है
- publication को concrete template hash की auditing से gate किया जा सकता है

यह एक deliberate security choice है, अस्थायी कमी नहीं।

### Contract Data Model

एक deployed contract निम्न डेटा store करता है:

- contract ID
- template name
- template hash
- owner
- asset symbol
- current balance
- contract state entries
- creation timestamp

### Deployment Rules

Contract deploy करने के लिए:

- deployer को valid contract ID reference करना होगा
- template name valid होना चाहिए
- template hash 64-character digest होना चाहिए
- template hash पहले से audit-approved और non-revoked होना चाहिए
- initial funding amount deployer से debit होकर contract balance में credit होती है

### Calls

Contract call करने के लिए:

- caller existing contract ID reference करता है
- method name valid होना चाहिए
- call amount zero होना चाहिए
- asset contract के asset से match होना चाहिए

Contract methods contract state अपडेट करती हैं और template rules के अनुसार contract के अपने balance को transfer कर सकती हैं।

### Built-In `escrow` Template

पहला built-in contract template `escrow` है।

Deployment parameters:

- `beneficiary` आवश्यक है
- `arbiter` वैकल्पिक है

Stored state:

- `beneficiary`
- यदि मौजूद हो तो `arbiter`
- `status`, प्रारंभिक मान `open`

Supported methods:

- `release`
- `refund`

Authorization model:

- contract owner कार्य कर सकता है
- optional arbiter भी कार्य कर सकता है

Behavior:

- `release` contract का पूरा balance beneficiary को transfer करता है और contract को `released` चिह्नित करता है
- `refund` contract का पूरा balance owner को वापस transfer करता है और contract को `refunded` चिह्नित करता है

यह template Gressus की इच्छित contract philosophy को दर्शाती है: सीमित, deterministic और auditable।

## On-Chain Audit Layer

Audit layer Gressus की परिभाषित करने वाली विशेषताओं में से एक है। यह contract publication को एक first-class on-chain workflow में बदल देती है, बजाय इसके कि code review पूरी तरह off-chain मान ली जाए।

### Audit Validator Registration

एक audit validator को `audit_validator_register` transaction submit करनी होती है, जो:

- कम से कम `10,000 GRS` stake करे
- एक `https://` domain दे
- एक KYC proof शामिल करे, जिसमें:
  - provider
  - subject hash
  - credential hash
  - expiration timestamp

Chain निम्न constraints लागू करती है:

- validator के पास stake lock करने के लिए पर्याप्त GRS होना चाहिए
- registration के समय KYC proof expired नहीं होनी चाहिए
- KYC subject hash unique होना चाहिए
- KYC credential hash unique होना चाहिए
- public domain unique होना चाहिए

महत्वपूर्ण रूप से, chain केवल hashed KYC references और metadata store करती है, raw personal identity data नहीं।

### Audit Requests

Contract template के publication approval के लिए requester `contract_audit_request` submit करता है, जिसमें:

- template name
- template hash
- policy version
- GRS में fee

वर्तमान protocol constants:

| पैरामीटर | वर्तमान नियम |
| --- | --- |
| Required audit approvals | 10 |
| Minimum validator stake | 10,000 GRS |
| Minimum audit fee | 10 GRS |
| Bootstrap demo audit fee | 1,000 GRS |

Request open होते ही fee debit हो जाती है। Request तब तक pending रहती है जब तक पर्याप्त approvals नहीं मिल जातीं या वह गणितीय रूप से सफल होना असंभव नहीं हो जाती।

### Audit Attestations

Registered validators `contract_audit_attestation` transactions submit कर सकते हैं।

हर attestation में शामिल होता है:

- request ID
- `approved = true` या `false`
- report hash

Chain द्वारा लागू नियम:

- validator registered होना चाहिए
- validator stake minimum के अनुरूप रहना चाहिए
- attestation के समय validator का KYC valid होना चाहिए
- एक validator प्रति request केवल एक बार attest कर सकता है
- request अभी भी pending होनी चाहिए

### Approval Rule और Quorum Reachability

किसी template को approve होने के लिए उसी template hash पर `10` positive attestations चाहिए।

Request तभी reject होती है जब शेष eligible validators अब required total approvals उत्पन्न नहीं कर सकते। दूसरे शब्दों में, protocol केवल negative attestation के कारण reject नहीं करता; वह तभी reject करता है जब success unreachable हो जाए।

यह सूक्ष्म अंतर महत्वपूर्ण है:

- यदि ठीक 10 eligible validators हों, तो एक rejection approval को असंभव बना देती है
- यदि 10 से अधिक eligible validators हों, तो कुछ rejections के बाद भी request pending रह सकती है

### Audit Rewards

Audit fees उन validators को क्रमिक रूप से दी जाती हैं जो attest करते हैं।

वर्तमान reward rule:

- प्रति attestation reward = `request_fee / 10`

Bootstrap demo में audit fee `1,000 GRS` है, इसलिए 10 approving validators में से प्रत्येक को `100 GRS` मिलते हैं।

### Approved Template Record

Approval सफल होने पर state में निम्न store होता है:

- template name
- template hash
- policy version
- originating request ID
- approval timestamp
- approving validator addresses की sorted list
- revocation status fields

Contract deployment publication की अनुमति देने से पहले इस approval state को जांचता है।

## Challenge, Revocation और Slashing

Approval हमेशा के लिए अंतिम नहीं है। Gressus पहले से approved templates को on-chain challenge करने की अनुमति देता है।

### Challenge खोलना

`contract_audit_challenge` transaction में शामिल होता है:

- template name
- template hash
- evidence hash
- challenge fee

वर्तमान protocol constants:

| पैरामीटर | वर्तमान नियम |
| --- | --- |
| Required challenge approvals | 10 |
| Minimum challenge fee | 10 GRS |
| Bootstrap demo challenge fee | 1,000 GRS |
| Slash amount per approving validator | 1,000 GRS |

किसी approved template hash के लिए एक समय में केवल एक pending challenge हो सकती है।

### Challenge Attestations

Validators `contract_audit_challenge_attestation` submit करते हैं, जिसमें:

- challenge ID
- approval या rejection
- report hash

Eligibility rules audit attestations जैसी ही हैं:

- validator registered होना चाहिए
- stake minimum पूरा करना चाहिए
- KYC valid रहना चाहिए
- प्रति validator प्रति challenge केवल एक attestation

### Sustained Challenge Outcome

यदि किसी challenge को `10` positive challenge attestations मिलती हैं:

- original approval revoke चिह्नित होती है
- revocation को challenge ID से जोड़ा जाता है
- हर original approving validator को अधिकतम `1,000 GRS` तक slash किया जाता है
- challenger को कुल slashed collateral प्राप्त होता है

Challenge attesters को भी challenge fee से उसी `fee / 10` नियम के अनुसार reward मिलती है।

### Rejected Challenge Outcome

Audit requests की तरह challenge तब तक pending रहती है जब तक success गणितीय रूप से संभव है। यह तभी reject होती है जब शेष eligible validator set required approvals प्रदान नहीं कर सकता।

### Revocation का दायरा

Revocation उस revoked template approval पर निर्भर नए deployments को रोकती है।

वर्तमान implementation उन contracts को **स्वचालित रूप से** unwind, freeze या destroy **नहीं** करती जो revocation से पहले deploy हो चुके हों। वर्तमान चरण में यह एक महत्वपूर्ण और जानबूझकर छोड़ी गई सीमा है।

## Asset और Economic Model

Ledger वर्तमान bootstrap flow के लिए `GRS` को protocol asset के रूप में उपयोग करता है।

### GRS की वर्तमान आर्थिक भूमिकाएँ

`GRS` का उपयोग निम्न में होता है:

- account balances
- validator staking collateral
- audit-request fees
- challenge fees
- validator reward payouts
- contract funding
- challengers को slashing transfers

### जो अभी अंतिम नहीं है

वर्तमान repository अभी कोई final monetary policy परिभाषित नहीं करती, जैसे:

- fixed maximum supply
- emission schedule
- staking yield schedule
- governance-controlled issuance policy
- fee burn policy

`mint` और `burn` protocol transaction types के रूप में मौजूद हैं, लेकिन कौन mint कर सकता है, किस authority से और किन issuance rules के तहत, यह policy layer अभी codebase में formalized नहीं है। व्यवहार में, genesis minting का उपयोग tests और demo flow में balances bootstrap करने के लिए किया जाता है।

## Persistence और Node Operation

### CLI Runtime

`go run ./cmd/gressus` चलाने पर bootstrap application flow execute होती है और validated chain JSON के रूप में print होती है।

### Repository Abstraction

Application `ChainRepository` interface पर निर्भर करती है, जिसमें `Load` और `Save` हैं, ताकि persistence domain boundary के पीछे रहे।

### MDBX Storage

जब CGO और compatible native compiler उपलब्ध हों, तब Gressus MDBX persistence का उपयोग करता है। MDBX adapter:

- chain metadata को blocks से अलग store करता है
- blocks को height के आधार पर index करता है
- block-hash से height का index बनाए रखता है
- save करने से पहले chain validate करता है
- updates को transactionally लिखता है

यह project को realistic persistence path देता है बिना protocol logic को storage engine से जोड़ने के।

### Portable Mode

जब MDBX उपलब्ध नहीं होता, application native persistence के बिना portable execution पर fallback करती है। इससे demo और tests storage layer के mature होने तक usable रहती हैं।

### Platform Coverage

Repository में पहले से Linux और Windows MDBX workflows, साथ ही portable no-CGO paths शामिल हैं, ताकि platform-specific drift का जोखिम घटे।

## Security Model

### Current Security Properties

लागू prototype पहले से कई महत्वपूर्ण सुरक्षा गुण enforce करता है:

- amounts unsigned integers के रूप में modeled हैं, floating point के रूप में नहीं
- transaction IDs normalized payloads से derive होती हैं
- blocks hash-linked हैं
- Merkle roots ordered transaction set को commit करती हैं
- state roots deterministic post-execution state को commit करती हैं
- chain validation genesis से execution replay करती है
- contract execution deterministic और template-based है
- audited publication concrete template hash से बंधी है
- validators को भाग लेने से पहले collateral stake करना पड़ता है
- validator uniqueness domain और KYC hash constraints से जांची जाती है
- raw KYC identity data on-chain store नहीं की जाती
- unsafe approved templates को revoke किया जा सकता है और approvers को slash किया जा सकता है

### Current Limitations और Open Risks

सिस्टम अभी भी एक prototype है और जानबूझकर अधूरा है। सबसे महत्वपूर्ण वर्तमान सीमाएँ हैं:

- अभी Ed25519 signatures नहीं हैं
- अभी account nonces या replay protection नहीं है
- addresses अभी भी richer identity objects के बजाय normalized strings हैं
- canonical serialization व्यवहार में deterministic है, लेकिन public protocol contract के रूप में formalized नहीं है
- अभी mempool नहीं है
- अभी RPC API नहीं है
- अभी peer-to-peer networking नहीं है
- अभी finalized consensus interface, validator lifecycle या fork-choice logic नहीं है
- वर्तमान proof-of-work उपयोग local integrity mechanism है, production network consensus design नहीं
- approval revocation के बाद पहले से deployed contracts को स्वतः remediate नहीं किया जाता
- off-chain KYC provider और audit-report production पर भरोसा chain के बाहर बना रहता है

ये छिपी हुई धारणाएँ नहीं हैं; ये roadmap के आगामी चरणों का स्पष्ट केंद्र हैं।

## Bootstrap Demo Flow

वर्तमान application service छह-block वाले एक संक्षिप्त scenario में पूरे ledger lifecycle का प्रदर्शन करती है:

1. Genesis block treasury और 10 future audit validators के लिए GRS mint करता है।
2. दूसरा block 10 audit validators को register करता है, जिनमें हर एक `10,000 GRS` stake करता है।
3. तीसरा block एक regular transfer और `escrow` template hash के लिए audit request शामिल करता है।
4. चौथा block 10 positive audit attestations रिकॉर्ड करता है और template को approve करता है।
5. पाँचवाँ block `demo-escrow` को `2,500 GRS` के साथ deploy करता है।
6. छठा block `release` call करता है और escrowed balance को `merchant-1` को भेजता है।

यह इसलिए महत्वपूर्ण है क्योंकि Gressus केवल diagram या roadmap document नहीं है। Repository में पहले से executable, test-backed reference flow मौजूद है जो genesis से audited contract execution तक design को exercise करता है।

## Roadmap

Roadmap वर्तमान bootstrap milestone के बाद चार भविष्य चरणों में संगठित है।

### Phase 0: Functional Bootstrap

आज लागू:

- DDD-oriented ledger bounded context
- application bootstrap service
- CLI adapter
- chain validation और tamper-detection tests
- deterministic Merkle और state-root flow
- contract deployment और execution
- on-chain audit approval
- challenge, revocation और slashing
- MDBX repository adapter
- formatting, vet, vulnerability और platform checks सहित CI scaffold

### Phase 1: Cryptographic Integrity

आगामी योजना:

- Ed25519 wallet keys और signed transactions
- account nonces के माध्यम से replay protection
- canonical serialization को stable public contract बनाना
- transaction और block validation के लिए fuzz tests
- richer address value objects

### Phase 2: Node Foundations

नियोजित:

- broader chain persistence के लिए repository interfaces
- blocks और chain metadata के लिए persistent storage को general node capability बनाना
- mempool validation और deterministic ordering
- blocks, transactions और chain state के लिए RPC read endpoints
- local node process शुरू करने वाले integration tests

### Phase 3: Consensus And Networking

नियोजित:

- explicit consensus interface
- validator lifecycle model
- peer discovery और gossip protocol
- fork-choice rules और finality strategy
- invalid blocks और malformed peers के लिए adversarial tests

### Phase 4: Release Maturity

नियोजित:

- required CI checks के साथ protected `main` और `develop`
- signed release tags
- published release checksums और SBOM artifacts
- staging और production deployment environments

## रणनीतिक स्थिति

Gressus को general-purpose chain की बजाय high-assurance contract-publication ledger prototype के रूप में समझना अधिक उचित है।

इसके वर्तमान differentiators हैं:

- deterministic state-root committed execution
- open-ended VM logic के बजाय template-based contracts
- template hashes से बंधा on-chain publication workflow
- failed audits के लिए post-approval revocation और slashing
- एक codebase जो fuller node architecture की ओर evolve होने के लिए पहले से व्यवस्थित है

यह Gressus को उन domains के लिए विशेष रूप से दिलचस्प बनाता है जहाँ contract safety, audit traceability और deterministic replay unrestricted programmability से अधिक महत्वपूर्ण हैं।

## निष्कर्ष

Gressus पहले से code में एक सुसंगत protocol thesis प्रदर्शित करता है:

- एक blockchain को data और executed state दोनों commit करने चाहिए
- contract publication governed, auditable और challengeable होनी चाहिए
- deterministic templates consensus risk घटा सकते हैं
- security-sensitive behavior को informal process के बजाय domain model में रहना चाहिए

वर्तमान system अभी भी prototype है, और roadmap cryptographic, networking और release-maturity gaps को खुलकर स्वीकार करता है। लेकिन foundation वास्तविक है: ledger चलती है, validate करती है, persist करती है, contracts execute करती है, audit participants को reward देती है और unsafe template approvals को on-chain state transitions के माध्यम से revoke करती है।

लागू determinism और स्पष्ट रूप से क्रमबद्ध evolution का यह संयोजन ही Gressus का मूल है।
