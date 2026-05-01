# Livre Blanc Gressus

Version: brouillon aligné sur le dépôt  
Statut: prototype bootstrap avec capacités de Phase 0 implémentées et phases futures définies dans la feuille de route  
Mis à jour: 2026-04-19

## Résumé

Gressus est un prototype de blockchain écrit en Go, construit autour de transitions d'état déterministes, de smart contracts fondés sur des templates et d'une couche d'audit on-chain qui gouverne la publication des contrats avant leur déploiement. Au lieu d'exposer une machine virtuelle généraliste, Gressus limite l'exécution à des templates de contrat explicites dont le hash exact doit d'abord être approuvé par des validateurs d'audit enregistrés. Cela réduit la surface d'exécution, simplifie le replay et la validation, et fait de la publication du contrat elle-même une partie du ledger.

Le dépôt actuel implémente déjà un flux de bout en bout significatif: mint de genèse, minage de blocs, validation des transactions, racines de Merkle, engagements `state_root`, déploiement déterministe de contrats et appels de contrats, enregistrement des validateurs d'audit avec stake et métadonnées KYC, approbation auditée des templates, contestations après approbation, slashing des validateurs, exécution CLI et persistance MDBX lorsque le support natif est disponible. Ce livre blanc décrit en détail ce noyau déjà implémenté et distingue clairement les éléments de la roadmap qui restent planifiés.

## Statut Et Portée

Ce document est volontairement aligné sur l'état réel du dépôt aujourd'hui.

| Domaine | Statut actuel |
| --- | --- |
| Noyau ledger orienté DDD | Implémenté |
| Minage et validation des blocs | Implémenté |
| Engagements Merkle root et state root | Implémenté |
| Smart contracts basés sur des templates | Implémenté |
| Template intégré `escrow` | Implémenté |
| Workflow d'audit on-chain des contrats | Implémenté |
| Contestation, révocation et slashing | Implémenté |
| Adaptateur de persistance MDBX | Implémenté |
| Démonstration bootstrap via CLI | Implémenté |
| Signatures Ed25519 | Planifié |
| Protection contre le replay avec des nonces | Planifié |
| Contrat public stable de sérialisation canonique | Planifié |
| API RPC de lecture | Planifié |
| Mempool et intégration du processus de nœud | Planifié |
| Réseau pair-à-pair | Planifié |
| Interface de consensus et règles de fork choice | Planifié |
| Durcissement des releases et pipeline SBOM/checksums | Planifié |

## Problématique

De nombreux systèmes blockchain optimisent d'abord la programmabilité sans contrainte puis tentent de réintroduire la sécurité plus tard. Ce compromis augmente souvent la complexité du replay, élargit la surface de validation et rend plus difficile le raisonnement sur l'exécution critique pour le consensus.

Gressus adopte une approche différente:

- l'exécution déterministe est prioritaire sur la programmabilité illimitée
- la publication des contrats est gouvernée par des approbations d'audit on-chain explicites
- l'état du protocole doit pouvoir être rejoué facilement depuis la genèse
- les règles de domaine doivent vivre dans un noyau propre et non dans les adaptateurs
- les préoccupations de stockage et de livraison doivent rester remplaçables

Le résultat est un système plus restreint mais plus auditable: l'exécution des contrats est fondée sur des templates, l'approbation est liée à un hash de template précis, et les templates approuvés peuvent être contestés puis révoqués s'ils se révèlent non sûrs.

## Principes De Conception

### 1. Le Déterminisme Avant La Flexibilité

Le comportement critique pour le consensus doit pouvoir être rejoué à partir du flux de transactions. Gressus privilégie donc des transitions d'état explicites et des handlers de templates plutôt qu'une VM généraliste.

### 2. L'Auditabilité Avant La Publication

Les smart contracts ne sont pas publiés directement dans le système sans approbation préalable. Un template doit d'abord passer par un processus d'audit on-chain lié à un hash de template concret et à une version de politique.

### 3. Surface De Confiance Réduite

Le système cherche à éviter les sémantiques d'exécution ambiguës. Les transactions, blocs, états de contrat, enregistrements d'audit et approbations sont tous modélisés explicitement dans le domaine.

### 4. Structure Domain-Driven

Le ledger central est organisé comme un bounded context. L'orchestration applicative, la livraison CLI et la persistance sont séparées du modèle.

### 5. Runtime Portable Et Évolutif

La même application peut fonctionner avec un dépôt en mémoire en mode portable ou avec MDBX lorsque les outils natifs sont disponibles. Cela facilite le développement sans figer l'architecture autour d'un choix de stockage temporaire.

## Vue D'Ensemble Du Système

À haut niveau, Gressus fonctionne ainsi:

1. Les transactions sont créées et validées comme objets explicites du domaine.
2. Les transactions sont regroupées en blocs.
3. Chaque bloc engage à la fois une racine de Merkle pour l'intégrité des transactions et un `state_root` pour l'état déterministe après exécution.
4. La validation de la chaîne rejoue le ledger depuis la genèse, réexécute les transactions, recalcule le state root de chaque bloc et rejette toute divergence.
5. Le déploiement d'un contrat n'est autorisé que si le hash de template référencé a déjà été approuvé par le sous-système d'audit on-chain.
6. Les templates approuvés peuvent ensuite être contestés; une contestation soutenue révoque l'approbation et applique un slashing aux approbateurs initiaux.

Cela crée deux couches de sécurité:

- l'intégrité des données via les blocs chaînés, les hashes, les racines de Merkle et les state roots
- l'intégrité de publication via l'audit, la contestation et la révocation

## Architecture

Gressus est structuré comme un système DDD léger avec un seul bounded context actuel: `ledger`.

### Couche Domaine

`internal/domain/ledger`

Il s'agit du cœur du protocole. Cette couche contient:

- des entités telles que `Transaction`, `Block` et `Contract`
- la racine d'agrégat `Chain`
- des objets-valeur tels que `Address`, `AssetSymbol`, `Hash` et `TransactionType`
- le moteur de transition d'état déterministe
- les règles d'exécution des contrats
- les règles d'enregistrement des validateurs d'audit, des demandes d'audit et des contestations

### Couche Application

`internal/application/bootstrap`

Cette couche orchestre le cas d'usage de démonstration. Elle construit une chaîne complète de la genèse jusqu'à l'approbation auditée et à l'exécution du contrat sans intégrer les règles métier dans le service applicatif.

### Couche Infrastructure

`internal/infrastructure/persistence/mdbxstore`

Cette couche fournit la persistance MDBX pour l'agrégat `Chain`. Elle reste en dehors du domaine afin que les préoccupations de stockage ne contaminent pas le comportement du protocole.

### Couche Livraison

`cmd/gressus`

La CLI est actuellement l'adaptateur principal. Elle ouvre un dépôt si possible, charge ou construit la chaîne de démonstration, la valide et imprime la chaîne résultante en JSON.

## Modèle Du Ledger

### Adresses Et Actifs

Le prototype actuel utilise des adresses normalisées sous forme de chaînes et des symboles d'actifs en majuscules. Cela reste volontairement simple en Phase 0. La roadmap prévoit déjà une modélisation plus riche des adresses et des identités.

### Transactions

Le modèle de transaction est explicite et typé. L'implémentation actuelle prend en charge les types suivants:

| Type de transaction | Rôle |
| --- | --- |
| `transfer` | Déplacer un solde d'actif entre des adresses |
| `mint` | Créer un solde d'actif |
| `burn` | Détruire un solde d'actif |
| `contract_deploy` | Déployer une instance de contrat depuis un template approuvé |
| `contract_call` | Exécuter une méthode sur un contrat existant |
| `audit_validator_register` | Enregistrer un validateur d'audit avec stake GRS et métadonnées |
| `contract_audit_request` | Ouvrir une demande d'audit pour un hash de template et une version de politique |
| `contract_audit_attestation` | Enregistrer l'approbation ou le rejet d'un validateur d'audit |
| `contract_audit_challenge` | Contester un template déjà approuvé |
| `contract_audit_challenge_attestation` | Enregistrer l'approbation ou le rejet d'une contestation |

Les IDs de transaction sont dérivés du payload de transaction et non de métadonnées mutables. Dans l'implémentation actuelle, cela se fait par hash d'un payload JSON normalisé. La roadmap prévoit de transformer cette sérialisation canonique en contrat public stable.

### Blocs

Chaque bloc contient:

- `index`
- `timestamp`
- des `transactions` ordonnées
- `state_root`
- `merkle_root`
- `previous_hash`
- `nonce`
- `hash`

La règle de consensus bootstrap actuelle est une preuve de travail simple: le hash du bloc doit commencer par un nombre de zéros hexadécimaux égal à la difficulté configurée. Cela fournit une garantie d'intégrité pour le prototype, mais ce n'est pas encore un système complet de consensus réseau.

### Chaîne

L'agrégat `Chain` est responsable de:

- créer le bloc de genèse
- miner de nouveaux blocs
- valider la chaîne complète
- rejouer les transitions d'état
- résoudre les soldes, contrats, validateurs, demandes d'audit, approbations et contestations à partir de l'état engagé

## Modèle D'État Déterministe

L'une des propriétés les plus importantes de Gressus est que l'exécution est engagée via le state root.

Le snapshot d'état interne suit:

- les soldes
- les contrats déployés
- les validateurs d'audit enregistrés
- les demandes d'audit
- les contestations d'audit
- les templates approuvés

Après l'application des transactions d'un bloc, le système sérialise une vue canonique de cet état et la hashe dans un `state_root`. Lors de la validation, la chaîne est rejouée bloc par bloc et chaque `state_root` est recalculé. Si un payload de transaction, une transition d'état ou un résultat de contrat diffère, la validation échoue.

Conceptuellement:

- `tx_id = sha256(normalized_transaction_payload)`
- `merkle_root = Merkle(tx_id...)`
- `state_root = sha256(normalized_state_snapshot)`
- `block_hash = sha256(normalized_block_payload)`

Dans l'implémentation actuelle, ces payloads normalisés sont encodés en JSON structuré avec des règles de tri déterministes lorsque c'est nécessaire, notamment pour les paramètres de contrat, l'état des contrats, les listes d'approbateurs et les enregistrements d'état persistés.

## Modèle De Smart Contract

### Pourquoi Des Contrats Basés Sur Des Templates

Gressus n'exécute actuellement ni bytecode arbitraire ni langage de script généraliste. À la place, le déploiement et l'exécution des contrats passent par des handlers de templates intégrés. Cela offre plusieurs avantages:

- la logique d'exécution est explicite et révisable
- le replay reste déterministe
- le coût de validation est plus facile à raisonner
- la publication peut être conditionnée par l'audit d'un hash de template concret

Il s'agit d'un choix de sécurité délibéré, et non d'une omission provisoire.

### Modèle De Données Du Contrat

Un contrat déployé stocke:

- l'ID du contrat
- le nom du template
- le hash du template
- le propriétaire
- le symbole de l'actif
- le solde courant
- les entrées d'état du contrat
- le timestamp de création

### Règles De Déploiement

Pour déployer un contrat:

- le déployeur doit référencer un ID de contrat valide
- le nom du template doit être valide
- le hash du template doit être un digest de 64 caractères
- le hash du template doit déjà être approuvé et non révoqué
- tout montant de financement initial est débité du déployeur et crédité au solde du contrat

### Appels

Pour appeler un contrat:

- l'appelant référence un ID de contrat existant
- le nom de la méthode doit être valide
- le montant de l'appel doit être nul
- l'actif doit correspondre à celui du contrat

Les méthodes de contrat mettent à jour l'état du contrat et peuvent transférer le solde propre du contrat selon les règles du template.

### Template Intégré `escrow`

Le premier template intégré est `escrow`.

Paramètres de déploiement:

- `beneficiary` est requis
- `arbiter` est optionnel

État stocké:

- `beneficiary`
- `arbiter` s'il existe
- `status`, initialement `open`

Méthodes prises en charge:

- `release`
- `refund`

Modèle d'autorisation:

- le propriétaire du contrat peut agir
- l'arbitre optionnel peut également agir

Comportement:

- `release` transfère le solde complet du contrat au bénéficiaire et marque le contrat comme `released`
- `refund` transfère le solde complet du contrat vers le propriétaire et marque le contrat comme `refunded`

Ce template illustre la philosophie de contrat recherchée: restreinte, déterministe et auditable.

## Couche D'Audit On-Chain

La couche d'audit est l'une des caractéristiques les plus distinctives de Gressus. Elle transforme la publication des contrats en un workflow on-chain de premier ordre au lieu de supposer que la revue de code se déroule totalement en dehors du système.

### Enregistrement D'Un Validateur D'Audit

Un validateur d'audit doit soumettre une transaction `audit_validator_register` qui:

- stake au moins `10,000 GRS`
- fournit un domaine `https://`
- inclut une preuve KYC avec:
  - provider
  - subject hash
  - credential hash
  - timestamp d'expiration

La chaîne applique plusieurs contraintes:

- le validateur doit disposer de suffisamment de GRS pour verrouiller le stake
- la preuve KYC ne doit pas être expirée lors de l'enregistrement
- le subject hash KYC doit être unique
- le credential hash KYC doit être unique
- le domaine public doit être unique

De manière importante, la chaîne stocke uniquement des références KYC hachées et des métadonnées, jamais des données personnelles brutes.

### Demandes D'Audit

Pour demander l'approbation de publication d'un template de contrat, un demandeur soumet `contract_audit_request` avec:

- le nom du template
- le hash du template
- la version de politique
- des frais en GRS

Constantes actuelles du protocole:

| Paramètre | Règle actuelle |
| --- | --- |
| Approbations d'audit requises | 10 |
| Stake minimum d'un validateur | 10,000 GRS |
| Frais minimum d'audit | 10 GRS |
| Frais d'audit dans la démo bootstrap | 1,000 GRS |

Les frais sont débités lors de l'ouverture de la demande. La demande reste en attente jusqu'à ce qu'elle rassemble suffisamment d'approbations ou qu'elle ne puisse plus mathématiquement aboutir.

### Attestations D'Audit

Les validateurs enregistrés peuvent soumettre des transactions `contract_audit_attestation`.

Chaque attestation inclut:

- l'ID de la demande
- `approved = true` ou `false`
- un report hash

Règles imposées par la chaîne:

- le validateur doit être enregistré
- son stake doit toujours respecter le minimum
- son enregistrement KYC doit toujours être valide au moment de l'attestation
- un validateur ne peut attester qu'une seule fois par demande
- la demande doit encore être en attente

### Règle D'Approbation Et Atteignabilité Du Quorum

Un template n'est approuvé qu'après `10` attestations positives pour un même hash de template.

La demande n'est rejetée que lorsque les validateurs éligibles restants ne peuvent plus produire le nombre total d'approbations requis. Autrement dit, le protocole ne rejette pas simplement parce qu'une attestation négative existe; il rejette lorsque le succès devient impossible.

Cette nuance est importante:

- avec exactement 10 validateurs éligibles, un seul rejet rend l'approbation impossible
- avec plus de 10 validateurs éligibles, une demande peut rester en attente malgré certains rejets

### Récompenses D'Audit

Les frais d'audit sont distribués progressivement aux validateurs qui attestent.

Règle actuelle de récompense:

- récompense par attestation = `request_fee / 10`

Dans la démo bootstrap, les frais d'audit sont de `1,000 GRS`, donc chacun des 10 validateurs approbateurs reçoit `100 GRS`.

### Enregistrement D'Un Template Approuvé

Lorsque l'approbation réussit, l'état stocke:

- le nom du template
- le hash du template
- la version de politique
- l'ID de la demande d'origine
- le timestamp d'approbation
- la liste triée des adresses des validateurs approbateurs
- les champs d'état de révocation

Le déploiement de contrats vérifie cet état avant d'autoriser la publication.

## Contestation, Révocation Et Slashing

L'approbation n'est pas définitive pour toujours. Gressus permet de contester on-chain des templates auparavant approuvés.

### Ouverture D'Une Contestation

Une transaction `contract_audit_challenge` inclut:

- le nom du template
- le hash du template
- un evidence hash
- des frais de contestation

Constantes actuelles du protocole:

| Paramètre | Règle actuelle |
| --- | --- |
| Approbations requises pour une contestation | 10 |
| Frais minimum de contestation | 10 GRS |
| Frais de contestation dans la démo bootstrap | 1,000 GRS |
| Slashing par validateur approbateur | 1,000 GRS |

Une seule contestation en attente peut exister à la fois pour un hash de template approuvé donné.

### Attestations De Contestation

Les validateurs soumettent `contract_audit_challenge_attestation` avec:

- l'ID de la contestation
- approbation ou rejet
- un report hash

Les règles d'éligibilité sont les mêmes que pour l'audit:

- le validateur doit être enregistré
- le stake doit respecter le minimum
- le KYC doit toujours être valide
- une seule attestation par validateur et par contestation

### Résultat D'Une Contestation Soutenue

Si une contestation obtient `10` attestations positives:

- l'approbation initiale est marquée comme révoquée
- la révocation est liée à l'ID de la contestation
- chaque validateur approbateur d'origine subit un slashing pouvant aller jusqu'à `1,000 GRS`
- le contestataire reçoit le collatéral total slashé

Les validateurs qui attestent la contestation sont également rémunérés à partir des frais de contestation selon la même règle `fee / 10`.

### Résultat D'Une Contestation Rejetée

Comme pour les demandes d'audit, une contestation reste en attente tant que le succès demeure mathématiquement atteignable. Elle n'est rejetée que lorsque l'ensemble restant de validateurs éligibles ne peut plus fournir les approbations requises.

### Portée De La Révocation

La révocation empêche tout nouveau déploiement reposant sur l'approbation révoquée d'un template.

L'implémentation actuelle **ne** défait **pas**, ne gèle **pas** et ne détruit **pas** automatiquement les contrats déjà déployés avant la révocation. C'est une limite intentionnelle et importante à comprendre à ce stade.

## Modèle D'Actif Et Modèle Économique

Le ledger utilise actuellement `GRS` comme actif protocolaire pour le flux bootstrap.

### Rôles Économiques Actuels De GRS

`GRS` est utilisé pour:

- les soldes de comptes
- le collatéral de stake des validateurs
- les frais de demandes d'audit
- les frais de contestation
- les récompenses versées aux validateurs
- le financement des contrats
- les transferts issus du slashing vers les contestataires

### Ce Qui N'Est Pas Encore Définitif

Le dépôt actuel **ne** définit **pas** encore une politique monétaire finale, telle que:

- une offre maximale fixe
- un calendrier d'émission
- un schéma de rendement de staking
- une politique d'émission gouvernée par la gouvernance
- une politique de burn des frais

`mint` et `burn` existent comme types de transaction du protocole, mais la couche de politique qui détermine qui peut minter, avec quelle autorité et selon quelles règles d'émission n'est pas encore formalisée dans le code actuel. En pratique, le mint de genèse sert au bootstrap des soldes dans les tests et la démo.

## Persistance Et Fonctionnement Du Nœud

### Runtime CLI

L'exécution de `go run ./cmd/gressus` lance le flux bootstrap de l'application et imprime la chaîne validée résultante au format JSON.

### Abstraction De Dépôt

L'application dépend d'une interface `ChainRepository` avec `Load` et `Save`, ce qui maintient la persistance derrière une frontière du domaine.

### Stockage MDBX

Lorsque CGO et un compilateur natif compatible sont disponibles, Gressus utilise la persistance MDBX. L'adaptateur MDBX:

- stocke les métadonnées de chaîne séparément des blocs
- indexe les blocs par hauteur
- maintient un index hash de bloc vers hauteur
- valide la chaîne avant sauvegarde
- écrit les mises à jour de façon transactionnelle

Cela fournit au projet une voie réaliste de persistance sans coupler la logique protocolaire au moteur de stockage.

### Mode Portable

Lorsque MDBX n'est pas disponible, l'application bascule en exécution portable sans persistance native. Cela maintient la démo et les tests utilisables pendant la maturation de la couche de stockage.

### Couverture Plateforme

Le dépôt inclut déjà des workflows MDBX pour Linux et Windows, ainsi que des chemins portables sans CGO, afin de réduire le risque de dérive spécifique à une plateforme.

## Modèle De Sécurité

### Propriétés De Sécurité Actuelles

Le prototype implémenté applique déjà plusieurs garanties importantes:

- les montants sont modélisés comme des entiers non signés et non en virgule flottante
- les IDs de transaction dérivent de payloads normalisés
- les blocs sont liés par hash
- les racines de Merkle engagent l'ensemble ordonné des transactions
- les state roots engagent l'état déterministe après exécution
- la validation de chaîne rejoue l'exécution depuis la genèse
- l'exécution des contrats est déterministe et fondée sur des templates
- la publication auditée est liée à un hash de template concret
- les validateurs doivent verrouiller un collatéral avant de participer
- l'unicité des validateurs est vérifiée via des contraintes sur le domaine et les hashes KYC
- aucune donnée KYC brute n'est stockée on-chain
- les templates approuvés non sûrs peuvent être révoqués et leurs approbateurs peuvent subir un slashing

### Limites Actuelles Et Risques Ouverts

Le système reste un prototype et demeure volontairement incomplet. Les limites les plus importantes aujourd'hui sont:

- pas encore de signatures Ed25519
- pas encore de nonces de compte ni de protection contre le replay
- les adresses restent des chaînes normalisées au lieu d'objets d'identité plus riches
- la sérialisation canonique est déterministe en pratique mais pas encore formalisée comme contrat public du protocole
- il n'y a pas encore de mempool
- il n'y a pas encore d'API RPC
- il n'y a pas encore de réseau pair-à-pair
- il n'existe pas encore d'interface de consensus finalisée, de cycle de vie des validateurs ni de logique de fork choice
- l'usage actuel de proof-of-work est un mécanisme local d'intégrité, pas un design de consensus de production
- les contrats déjà déployés ne sont pas remédiés automatiquement après révocation
- la confiance envers le fournisseur KYC off-chain et la production des rapports d'audit demeure externe à la chaîne

Ces éléments ne sont pas des hypothèses cachées; ils constituent le cœur explicite des prochaines phases de la roadmap.

## Flux De Démonstration Bootstrap

Le service applicatif actuel démontre l'ensemble du cycle de vie du ledger dans un scénario compact de six blocs:

1. Le bloc de genèse mint des GRS pour la trésorerie et pour 10 futurs validateurs d'audit.
2. Un deuxième bloc enregistre les 10 validateurs d'audit, chacun avec un stake de `10,000 GRS`.
3. Un troisième bloc inclut un transfert classique ainsi qu'une demande d'audit pour le hash du template `escrow`.
4. Un quatrième bloc enregistre 10 attestations d'audit positives et approuve le template.
5. Un cinquième bloc déploie `demo-escrow` avec un financement de `2,500 GRS`.
6. Un sixième bloc appelle `release`, envoyant le solde de l'escrow à `merchant-1`.

Ceci est important parce que Gressus n'est pas seulement un schéma ou un document de roadmap. Le dépôt contient déjà un flux de référence exécutable et couvert par des tests, qui exerce le design depuis la genèse jusqu'à l'exécution auditée des contrats.

## Roadmap

La roadmap est organisée en quatre phases après le jalon bootstrap actuel.

### Phase 0: Functional Bootstrap

Déjà implémenté:

- bounded context ledger orienté DDD
- service applicatif bootstrap
- adaptateur CLI
- tests de validation de chaîne et de détection de falsification
- flux déterministe Merkle/state root
- déploiement et exécution de contrats
- approbation d'audit on-chain
- contestation, révocation et slashing
- adaptateur de dépôt MDBX
- socle CI avec formatage, vet, vulnérabilités et contrôles de plateforme

### Phase 1: Cryptographic Integrity

Planifié ensuite:

- clés de wallet Ed25519 et transactions signées
- protection contre le replay via les nonces de compte
- sérialisation canonique comme contrat public stable
- fuzz tests pour la validation des transactions et des blocs
- objets-valeur d'adresse plus riches

### Phase 2: Node Foundations

Planifié:

- interfaces de dépôt pour une persistance plus large de la chaîne
- stockage persistant des blocs et métadonnées comme capacité plus générale du nœud
- validation mempool et ordonnancement déterministe
- endpoints RPC de lecture pour blocs, transactions et état de chaîne
- tests d'intégration lançant un processus local de nœud

### Phase 3: Consensus And Networking

Planifié:

- interface explicite de consensus
- modèle de cycle de vie des validateurs
- découverte de pairs et protocole gossip
- stratégie de fork choice et finality
- tests adversariaux pour pairs malformés et blocs invalides

### Phase 4: Release Maturity

Planifié:

- branches `main` et `develop` protégées par des checks requis
- tags de release signés
- publication de checksums et d'artefacts SBOM
- environnements de déploiement pour staging et production

## Positionnement Stratégique

Gressus doit être compris comme un prototype de ledger de publication de contrats à haute assurance plutôt qu'une chaîne à usage général.

Ses différenciateurs actuels sont:

- une exécution déterministe engagée par state root
- des contrats fondés sur des templates plutôt qu'une logique de VM ouverte
- un workflow de publication on-chain lié à des hashes de template
- une révocation après approbation et un slashing pour les audits défaillants
- une base de code déjà organisée pour évoluer vers une architecture de nœud plus complète

Cela rend Gressus particulièrement intéressant pour les domaines où la sûreté des contrats, la traçabilité de l'audit et le replay déterministe comptent davantage que la programmabilité illimitée.

## Conclusion

Gressus démontre déjà dans le code une thèse protocolaire cohérente:

- une blockchain devrait engager à la fois les données et l'état exécuté
- la publication des contrats devrait être gouvernée, auditable et contestable
- des templates déterministes peuvent réduire le risque de consensus
- le comportement sensible pour la sécurité doit vivre dans le modèle de domaine, et non dans des processus informels

Le système actuel reste un prototype, et la roadmap reconnaît ouvertement les éléments manquants en cryptographie, réseau et maturité de release. Mais la base est réelle: le ledger fonctionne, valide, persiste, exécute des contrats, rémunère les participants à l'audit et révoque des approbations de templates non sûrs par des transitions d'état on-chain.

Cette combinaison entre déterminisme déjà implémenté et évolution clairement séquencée constitue le cœur de Gressus.
