# Gressus 白皮书

版本：与代码仓库对齐的草案  
状态：已实现 Phase 0 能力、并包含路线图后续阶段的 bootstrap 原型  
更新日期：2026-04-19

## 摘要

Gressus 是一个基于 Go 的区块链原型，围绕确定性状态转换、基于模板的智能合约以及在合约部署前治理合约发布的链上审计层构建。它并不暴露通用虚拟机，而是将执行限制在显式定义的合约模板上；这些模板的精确哈希必须先获得已注册审计验证者的批准。这样可以缩小执行面、简化重放与验证，并使合约发布本身成为账本的一部分。

当前仓库已经实现了一条有意义的端到端流程：创世增发、区块挖掘、交易校验、Merkle 根、`state_root` 提交、确定性合约部署与调用、带有质押和 KYC 元数据的审计验证者注册、模板审计批准、批准后的挑战机制、验证者惩罚、CLI 执行，以及在具备原生支持时基于 MDBX 的持久化。本文档详细说明这一已实现的核心能力，并明确区分那些仍处于路线图中的未来计划。

## 状态与范围

本文档有意与当前代码仓库的真实状态保持一致。

| 领域 | 当前状态 |
| --- | --- |
| 面向 DDD 的 ledger 核心 | 已实现 |
| 区块挖掘与验证 | 已实现 |
| Merkle root 与 state root 提交 | 已实现 |
| 基于模板的智能合约 | 已实现 |
| 内置 `escrow` 模板 | 已实现 |
| 链上合约审计流程 | 已实现 |
| Challenge、撤销与 slashing | 已实现 |
| MDBX 持久化适配器 | 已实现 |
| CLI bootstrap 演示 | 已实现 |
| Ed25519 签名 | 计划中 |
| 基于 nonce 的重放保护 | 计划中 |
| 稳定公开的规范化序列化协议契约 | 计划中 |
| RPC 读取 API | 计划中 |
| 内存池与节点进程集成 | 计划中 |
| 点对点网络 | 计划中 |
| 共识接口与 fork-choice 规则 | 计划中 |
| 发布加固与 SBOM/checksum 流水线 | 计划中 |

## 问题陈述

许多区块链系统首先追求无限制的可编程性，之后再试图补回安全性。这样的权衡通常会增加重放复杂度、扩大验证面，并使得对共识关键执行的推理更加困难。

Gressus 选择了不同的路径：

- 优先保证确定性执行，而不是无限制的可编程性
- 合约发布由显式的链上审计批准机制控制
- 协议状态必须能够从创世开始轻松重放
- 领域规则应保留在清晰的核心模型中，而不是散落在适配器里
- 存储与交付层关注点应保持可替换

因此，Gressus 构建了一个更受约束但更可审计的系统：合约执行基于模板，批准与特定模板哈希绑定，而已批准模板在被证明不安全时可以被挑战和撤销。

## 设计原则

### 1. 先确定性，后灵活性

共识关键行为必须能够根据交易流进行重放。因此，Gressus 更偏向显式状态转换和模板处理器，而不是通用虚拟机。

### 2. 先可审计，再发布

智能合约不会在没有预先批准的情况下直接发布到系统中。模板必须先经过一个与具体模板哈希和策略版本绑定的链上审计流程。

### 3. 缩小可信面

系统努力避免含糊的执行语义。交易、区块、合约状态、审计记录和批准状态都在领域模型中被显式表达。

### 4. 领域驱动结构

核心账本被组织为一个 bounded context。应用编排、CLI 交付和持久化与模型分层隔离，而不是混杂在一起。

### 5. 可移植且可演进的运行时

同一应用既可以在便携模式下使用内存仓库运行，也可以在具备原生工具链时使用 MDBX。这使开发更容易，同时避免架构被暂时性的存储选择锁死。

## 系统概览

从高层看，Gressus 的工作方式如下：

1. 将交易创建并验证为显式的领域对象。
2. 将交易分组到区块中。
3. 每个区块同时提交用于交易完整性的 Merkle root，以及用于执行后确定性状态的 `state_root`。
4. 链验证从创世开始重放账本，重新执行交易，重新计算每个区块的 state root，并拒绝任何不匹配。
5. 只有当被引用的模板哈希已经获得链上审计子系统批准时，才允许智能合约部署。
6. 已批准模板之后仍可被挑战；一旦 challenge 成立，将撤销批准并对原批准者执行 slashing。

这形成了两层安全性：

- 通过区块链式链接、哈希、Merkle roots 和 state roots 保证数据完整性
- 通过审计批准、挑战与撤销保证发布完整性

## 架构

Gressus 被组织为一个轻量级 DDD 系统，目前只有一个 bounded context：`ledger`。

### 领域层

`internal/domain/ledger`

这是协议核心，包含：

- `Transaction`、`Block`、`Contract` 等实体
- `Chain` 聚合根
- `Address`、`AssetSymbol`、`Hash`、`TransactionType` 等值对象
- 确定性状态转换引擎
- 合约执行规则
- 审计验证者、审计请求和 challenge 相关规则

### 应用层

`internal/application/bootstrap`

该层编排演示用例。它从创世到审计批准再到合约执行，构建完整的 demo chain，同时不把领域规则塞进应用服务中。

### 基础设施层

`internal/infrastructure/persistence/mdbxstore`

该层为 `Chain` 聚合提供基于 MDBX 的持久化。它位于领域之外，避免存储引擎细节污染协议行为。

### 交付层

`cmd/gressus`

CLI 是当前的主要适配器。它会在可能时打开仓库、加载或创建 demo chain、进行验证，并以 JSON 输出结果链。

## 账本模型

### 地址与资产

当前原型使用规范化字符串地址和大写资产符号。这在 Phase 0 中是有意保持简单的。路线图已经明确提出后续将引入更丰富的地址与身份建模。

### 交易

交易模型是显式且类型化的。当前实现支持以下交易类型：

| 交易类型 | 用途 |
| --- | --- |
| `transfer` | 在地址之间转移资产余额 |
| `mint` | 创建资产余额 |
| `burn` | 销毁资产余额 |
| `contract_deploy` | 从已批准模板部署合约实例 |
| `contract_call` | 调用已有合约的方法 |
| `audit_validator_register` | 以 GRS 质押和元数据注册审计验证者 |
| `contract_audit_request` | 为模板哈希与策略版本发起审计请求 |
| `contract_audit_attestation` | 记录审计验证者的批准或拒绝 |
| `contract_audit_challenge` | 挑战此前已批准的模板 |
| `contract_audit_challenge_attestation` | 记录 challenge 的批准或拒绝 |

交易 ID 来源于交易 payload，而不是可变元数据。当前实现通过对规范化 JSON payload 进行哈希来完成。路线图计划把规范化序列化提升为稳定的公开协议契约。

### 区块

每个区块包含：

- `index`
- `timestamp`
- 有序的 `transactions`
- `state_root`
- `merkle_root`
- `previous_hash`
- `nonce`
- `hash`

当前 bootstrap 的共识规则是简单的 proof-of-work：区块哈希必须以与配置难度相同数量的前导零十六进制字符开头。这为原型提供了完整性门槛，但还不是完整的网络共识系统。

### 链

`Chain` 聚合负责：

- 创建创世区块
- 挖掘新区块
- 验证整条链
- 重放状态转换
- 从提交后的状态中解析余额、合约、验证者、审计请求、批准和挑战

## 确定性状态模型

Gressus 最重要的属性之一，是执行结果会被 state root 提交。

内部状态快照追踪以下内容：

- balances
- deployed contracts
- registered audit validators
- audit requests
- audit challenges
- approved templates

当一个区块的交易被应用后，系统会序列化该状态的规范视图并哈希为 `state_root`。在验证过程中，链会逐区块重放并重新计算每个 `state_root`。只要交易 payload、状态转换或合约结果有任意差异，验证就会失败。

概念上：

- `tx_id = sha256(normalized_transaction_payload)`
- `merkle_root = Merkle(tx_id...)`
- `state_root = sha256(normalized_state_snapshot)`
- `block_hash = sha256(normalized_block_payload)`

在当前实现中，这些规范化 payload 以结构化 JSON 编码，并在必要时采用确定性的排序规则，例如合约参数、合约状态、批准者列表和状态记录。

## 智能合约模型

### 为什么采用模板式合约

Gressus 当前不执行任意字节码，也不提供通用脚本语言。相反，合约部署与执行通过内置模板处理器完成。这样做有几个优势：

- 执行逻辑是显式且可审查的
- 重放保持确定性
- 更容易推理验证成本
- 发布可以被具体模板哈希的审计结果所门控

这是一个刻意的安全选择，而不是暂时性的缺失。

### 合约数据模型

一个已部署合约会存储：

- contract ID
- template name
- template hash
- owner
- asset symbol
- current balance
- contract state entries
- creation timestamp

### 部署规则

部署合约时：

- 部署者必须引用有效的 contract ID
- template name 必须有效
- template hash 必须是 64 字符摘要
- template hash 必须已经通过审计并且尚未撤销
- 初始注资金额会从部署者账户扣除并记入合约余额

### 调用

调用合约时：

- 调用者必须引用一个已有的 contract ID
- method name 必须有效
- call amount 必须为 0
- asset 必须与合约资产一致

合约方法会更新合约状态，并可按模板规则转移合约自身余额。

### 内置 `escrow` 模板

第一个内置模板是 `escrow`。

部署参数：

- `beneficiary` 为必填
- `arbiter` 为可选

存储状态：

- `beneficiary`
- 若存在则包含 `arbiter`
- `status`，初始值为 `open`

支持的方法：

- `release`
- `refund`

授权模型：

- 合约所有者可以操作
- 可选的仲裁者也可以操作

行为：

- `release` 将合约全部余额转给 beneficiary，并把状态标记为 `released`
- `refund` 将合约全部余额退回 owner，并把状态标记为 `refunded`

该模板体现了 Gressus 的合约哲学：收敛、确定、可审计。

## 链上审计层

审计层是 Gressus 最具辨识度的特性之一。它把合约发布变成一类一等链上工作流，而不是假定代码审查都发生在链下。

### 审计验证者注册

审计验证者必须提交 `audit_validator_register` 交易，该交易要求：

- 至少质押 `10,000 GRS`
- 提供一个 `https://` 域名
- 提交一份 KYC 证明，包含：
  - provider
  - subject hash
  - credential hash
  - expiration timestamp

链会强制以下约束：

- 验证者必须拥有足够的 GRS 以锁定质押
- 注册时 KYC 证明不能过期
- KYC subject hash 必须唯一
- KYC credential hash 必须唯一
- 公共域名必须唯一

重要的是，链上只保存哈希化的 KYC 引用和元数据，而不会保存原始个人身份信息。

### 审计请求

要请求某个合约模板的发布批准，请求者提交 `contract_audit_request`，其中包含：

- template name
- template hash
- policy version
- 以 GRS 计价的 fee

当前协议常量：

| 参数 | 当前规则 |
| --- | --- |
| 审计批准所需票数 | 10 |
| 验证者最小质押 | 10,000 GRS |
| 最低审计费用 | 10 GRS |
| Bootstrap 演示中的审计费用 | 1,000 GRS |

请求打开时会立即扣除费用。请求将保持 pending，直到收集到足够多的批准，或者在数学上已不可能成功。

### 审计证明（Attestations）

已注册验证者可以提交 `contract_audit_attestation` 交易。

每个 attestation 包含：

- request ID
- `approved = true` 或 `false`
- report hash

链上强制规则：

- 验证者必须已注册
- 验证者质押必须仍满足最低要求
- attestation 时验证者的 KYC 必须仍然有效
- 每个验证者针对同一请求只能 attestation 一次
- 请求必须仍处于 pending 状态

### 批准规则与法定人数可达性

某个模板只有在同一模板哈希上获得 `10` 个正向 attestation 后才会被批准。

请求只有在剩余合格验证者不可能再凑齐所需批准总数时，才会被拒绝。换句话说，协议不会仅因为出现负面 attestation 就直接拒绝；它只有在成功不可达时才拒绝。

这一点很重要：

- 当恰好只有 10 个合格验证者时，一个拒绝就会让批准变得不可能
- 当合格验证者超过 10 个时，即使已有一些拒绝，请求仍可能继续保持 pending

### 审计奖励

审计费用会按 attestation 逐步分配给验证者。

当前奖励规则：

- 每次 attestation 的奖励 = `request_fee / 10`

在 bootstrap 演示中，审计费为 `1,000 GRS`，因此 10 个批准验证者每人获得 `100 GRS`。

### 已批准模板记录

一旦批准成功，状态中将保存：

- template name
- template hash
- policy version
- originating request ID
- approval timestamp
- approving validator addresses 的排序列表
- revocation status fields

合约部署会在允许发布前检查这一批准状态。

## Challenge、撤销与 Slashing

批准并非永久最终。Gressus 允许对已批准模板发起链上挑战。

### 发起 Challenge

`contract_audit_challenge` 交易包含：

- template name
- template hash
- evidence hash
- challenge fee

当前协议常量：

| 参数 | 当前规则 |
| --- | --- |
| Challenge 所需批准数 | 10 |
| 最低 challenge 费用 | 10 GRS |
| Bootstrap 演示中的 challenge 费用 | 1,000 GRS |
| 每个原批准验证者的 slashing 数额 | 1,000 GRS |

对于同一个已批准模板哈希，同时只能存在一个 pending challenge。

### Challenge Attestations

验证者提交 `contract_audit_challenge_attestation`，其中包含：

- challenge ID
- 批准或拒绝
- report hash

其资格规则与审计 attestation 相同：

- 验证者必须已注册
- 质押必须满足最低要求
- KYC 必须仍然有效
- 每个验证者对每个 challenge 只能 attestation 一次

### Challenge 成立后的结果

如果某个 challenge 获得 `10` 个正向 challenge attestation：

- 原始批准会被标记为已撤销
- 撤销记录会关联到 challenge ID
- 每个原批准验证者会被最多 `1,000 GRS` 的 slashing
- 挑战者将获得全部被 slash 的抵押

Challenge 参与 attestation 的验证者也会从 challenge fee 中按照同样的 `fee / 10` 规则获得奖励。

### Challenge 被拒绝后的结果

与审计请求类似，只要成功在数学上仍然可达，challenge 就保持 pending。只有当剩余合格验证者已无法提供所需批准时，challenge 才会被拒绝。

### 撤销的范围

撤销会阻止任何依赖该已撤销模板批准的新部署。

当前实现**不会**自动回滚、冻结或销毁那些在撤销之前已经部署的合约。这是当前阶段一个刻意保留且非常重要的限制。

## 资产与经济模型

当前账本在 bootstrap 流程中使用 `GRS` 作为协议资产。

### GRS 的当前经济角色

`GRS` 被用于：

- 账户余额
- 验证者质押抵押品
- 审计请求费用
- Challenge 费用
- 验证者奖励分发
- 合约注资
- 向挑战者发放 slashing 转移

### 尚未最终确定的部分

当前仓库**尚未**定义最终货币政策，例如：

- 固定最大供应量
- 发行计划
- 质押收益计划
- 治理控制的发行政策
- 费用销毁政策

`mint` 和 `burn` 已作为协议交易类型存在，但“谁可以增发、依据何种权限、在何种发行规则下增发”的策略层尚未在当前代码中正式定义。实际上，创世增发目前主要用于测试和 demo 流程中的余额引导。

## 持久化与节点运行

### CLI 运行时

执行 `go run ./cmd/gressus` 会运行 bootstrap 应用流程，并以 JSON 输出验证后的链。

### 仓库抽象

应用依赖一个带有 `Load` 和 `Save` 的 `ChainRepository` 接口，从而把持久化放在领域边界之后。

### MDBX 存储

当存在 CGO 和兼容的原生编译器时，Gressus 使用 MDBX 持久化。MDBX 适配器：

- 将链元数据与区块分开存储
- 按高度索引区块
- 维护从区块哈希到高度的索引
- 在保存前先验证链
- 以事务方式写入更新

这为项目提供了现实的持久化路径，同时避免协议逻辑与存储引擎耦合。

### 便携模式

当 MDBX 不可用时，应用会退回到无原生持久化的便携执行模式。这保证了 demo 和测试在存储层成熟之前仍可用。

### 平台覆盖

仓库已经包含 Linux 与 Windows 的 MDBX 工作流，以及无 CGO 的便携路径，以降低平台漂移风险。

## 安全模型

### 当前安全属性

当前已实现的原型已经强制执行若干重要安全属性：

- 金额使用无符号整数而不是浮点数
- 交易 ID 来源于规范化 payload
- 区块通过哈希相连
- Merkle roots 提交有序交易集合
- state roots 提交执行后的确定性状态
- 链验证会从创世开始重放执行
- 合约执行是确定性的且基于模板
- 被审计的发布与具体模板哈希绑定
- 验证者参与前必须锁定抵押
- 验证者唯一性通过域名和 KYC 哈希约束来校验
- 原始 KYC 身份数据不会上链
- 不安全的已批准模板可以被撤销，其批准者可以被 slash

### 当前限制与开放风险

该系统仍然是一个原型，并且有意保持不完整。当前最重要的限制包括：

- 尚未实现 Ed25519 签名
- 尚未实现账户 nonce 或重放保护
- 地址仍然是规范化字符串，而不是更丰富的身份对象
- 规范化序列化在实践中是确定性的，但尚未正式成为公开协议契约
- 尚未实现 mempool
- 尚未实现 RPC API
- 尚未实现点对点网络
- 尚未完成最终的共识接口、验证者生命周期或 fork-choice 逻辑
- 当前 proof-of-work 的用途是本地完整性机制，而非生产级网络共识设计
- 批准撤销后，已部署合约不会被自动补救
- 对链下 KYC 提供方和审计报告生成流程的信任仍然位于链外

这些不是隐藏假设，而是后续路线图阶段的明确重点。

## Bootstrap 演示流程

当前应用服务用一个紧凑的六区块场景展示了完整的 ledger 生命周期：

1. 创世区块向 treasury 和 10 个未来审计验证者增发 GRS。
2. 第二个区块注册这 10 个审计验证者，每人质押 `10,000 GRS`。
3. 第三个区块包含一次普通转账，以及针对 `escrow` 模板哈希的审计请求。
4. 第四个区块记录 10 个正向审计 attestation，从而批准该模板。
5. 第五个区块部署注资 `2,500 GRS` 的 `demo-escrow`。
6. 第六个区块调用 `release`，把托管余额发送给 `merchant-1`。

这很重要，因为 Gressus 不只是一个图示或路线图文档。仓库已经包含一个可执行且有测试支撑的参考流程，它从创世一直覆盖到经审计批准后的合约执行。

## 路线图

路线图围绕当前 bootstrap 里程碑之后的四个阶段展开。

### Phase 0: Functional Bootstrap

当前已实现：

- 面向 DDD 的 ledger bounded context
- application bootstrap service
- CLI adapter
- 链验证与篡改检测测试
- 确定性的 Merkle 与 state-root 流程
- 合约部署与执行
- 链上审计批准
- challenge、撤销与 slashing
- MDBX 仓库适配器
- 包含格式检查、vet、漏洞检查和平台校验的 CI 基础设施

### Phase 1: Cryptographic Integrity

下一步计划：

- Ed25519 wallet keys 与 signed transactions
- 基于 account nonces 的 replay protection
- 将 canonical serialization 固化为稳定的公开契约
- 为交易与区块验证添加 fuzz tests
- 更丰富的 address value objects

### Phase 2: Node Foundations

计划中：

- 面向更广义链持久化的 repository interfaces
- 将 blocks 与 chain metadata 的持久化存储扩展为更通用的节点能力
- mempool validation 与 deterministic ordering
- 面向区块、交易和链状态的 RPC 读取端点
- 启动本地节点进程的集成测试

### Phase 3: Consensus And Networking

计划中：

- 显式共识接口
- 验证者生命周期模型
- 节点发现与 gossip 协议
- fork-choice 规则与 finality 策略
- 针对恶意区块与畸形对等节点的对抗性测试

### Phase 4: Release Maturity

计划中：

- 为 `main` 与 `develop` 配置必需校验保护
- 使用签名 release tags
- 发布 checksums 与 SBOM artifacts
- 提供 staging 与 production 部署环境

## 战略定位

Gressus 更适合被理解为一个高保证的合约发布账本原型，而不是一条通用链。

它当前的差异化特征包括：

- 由 state root 提交的确定性执行
- 基于模板的合约，而不是开放式 VM 逻辑
- 与模板哈希绑定的链上发布工作流
- 面向失败审计的批准后撤销与 slashing
- 一个已经按未来完整节点架构演进方向组织好的代码库

这使得 Gressus 特别适合那些对合约安全、审计可追踪性和确定性重放要求高于无限制可编程性的场景。

## 结论

Gressus 已经在代码中展示出一套连贯的协议主张：

- 区块链应同时提交数据与执行后的状态
- 合约发布应当可治理、可审计、可挑战
- 确定性模板可以降低共识风险
- 安全敏感行为应存在于领域模型中，而不是依赖非正式流程

当前系统仍然是原型，路线图也明确承认其在密码学、网络与发布成熟度方面尚有缺口。但它的基础是真实存在的：账本可以运行、验证、持久化、执行合约、向审计参与者支付奖励，并通过链上状态转换撤销不安全模板的批准。

这种“已实现的确定性”与“清晰分阶段演进”的结合，正是 Gressus 的核心。
