# Whitepaper de Gressus

Versión: borrador alineado con el repositorio  
Estado: prototipo bootstrap con capacidades de la Fase 0 implementadas y fases futuras definidas en el roadmap  
Actualizado: 2026-04-19

## Resumen

Gressus es un prototipo de blockchain en Go construido alrededor de transiciones de estado deterministas, contratos inteligentes basados en plantillas y una capa de auditoría on-chain que gobierna la publicación de contratos antes de su despliegue. En lugar de exponer una máquina virtual de propósito general, Gressus restringe la ejecución a plantillas explícitas de contrato cuyo hash exacto debe ser aprobado previamente por validadores de auditoría registrados. Esto reduce la superficie de ejecución, simplifica la reproducción y validación, y convierte la propia publicación del contrato en parte del ledger.

El repositorio actual ya implementa un flujo end-to-end significativo: mint de génesis, minado de bloques, validación de transacciones, raíces de Merkle, compromisos de `state_root`, despliegue y llamadas deterministas de contratos, registro de validadores de auditoría con stake y metadatos KYC, aprobación auditada de plantillas, desafíos posteriores a la aprobación, slashing de validadores, ejecución por CLI y persistencia basada en MDBX cuando hay soporte nativo disponible. Este whitepaper describe en detalle ese núcleo ya implementado y distingue con claridad los elementos del roadmap que todavía están planificados y no enviados.

## Estado Y Alcance

Este documento está alineado de forma intencional con el repositorio tal como existe hoy.

| Área | Estado actual |
| --- | --- |
| Núcleo ledger orientado a DDD | Implementado |
| Minado y validación de bloques | Implementado |
| Compromisos de Merkle root y state root | Implementado |
| Contratos inteligentes basados en plantillas | Implementado |
| Plantilla integrada `escrow` | Implementado |
| Flujo de auditoría on-chain de contratos | Implementado |
| Challenge, revocación y slashing | Implementado |
| Adaptador de persistencia MDBX | Implementado |
| Demo bootstrap por CLI | Implementado |
| Firmas Ed25519 | Planificado |
| Protección contra replay con nonces | Planificado |
| Contrato público estable de serialización canónica | Planificado |
| API RPC de lectura | Planificado |
| Mempool e integración de proceso de nodo | Planificado |
| Networking peer-to-peer | Planificado |
| Interfaz de consenso y reglas de fork-choice | Planificado |
| Endurecimiento de releases y pipeline de SBOM/checksums | Planificado |

## Planteamiento Del Problema

Muchos sistemas blockchain optimizan primero la programabilidad irrestricta e intentan recuperar la seguridad después. Ese intercambio suele aumentar la complejidad de replay, ampliar la superficie de validación y hacer más difícil razonar sobre la ejecución crítica para consenso.

Gressus toma un camino distinto:

- se prioriza la ejecución determinista sobre la programabilidad irrestricta
- la publicación de contratos queda gobernada por aprobaciones explícitas de auditoría on-chain
- el estado del protocolo debe poder reproducirse fácilmente desde génesis
- las reglas del dominio deben vivir en un núcleo limpio, no en adaptadores
- las preocupaciones de almacenamiento y entrega deben seguir siendo reemplazables

El resultado es un sistema más acotado pero más auditable: la ejecución de contratos se basa en plantillas, la aprobación queda vinculada a un hash de plantilla específico y las plantillas aprobadas pueden ser desafiadas y revocadas si se demuestra que no son seguras.

## Principios De Diseño

### 1. Determinismo Antes Que Flexibilidad

El comportamiento crítico para consenso debe poder reproducirse a partir del flujo de transacciones. Por eso Gressus favorece transiciones de estado explícitas y handlers de plantillas en lugar de una VM de propósito general.

### 2. Auditabilidad Antes Que Publicación

Los contratos inteligentes no se publican directamente en el sistema sin aprobación previa. Una plantilla debe superar primero un proceso de auditoría on-chain ligado a un hash de plantilla concreto y a una versión de política.

### 3. Superficie De Confianza Reducida

El sistema intenta evitar semánticas de ejecución ambiguas. Transacciones, bloques, estado de contratos, registros de auditoría y aprobaciones están modelados de forma explícita en el dominio.

### 4. Estructura Domain-Driven

El ledger central está organizado como un bounded context. La orquestación de aplicación, la entrega por CLI y la persistencia son capas separadas en lugar de estar mezcladas con el modelo.

### 5. Runtime Portátil Pero Evolutivo

La misma aplicación puede ejecutarse con un repositorio en memoria en modo portátil o con MDBX cuando existe soporte nativo. Esto facilita el desarrollo sin congelar la arquitectura alrededor de una decisión temporal de almacenamiento.

## Visión General Del Sistema

A alto nivel, Gressus funciona así:

1. Las transacciones se crean y validan como objetos explícitos del dominio.
2. Las transacciones se agrupan en bloques.
3. Cada bloque compromete tanto una raíz de Merkle para la integridad de transacciones como un `state_root` para el estado determinista posterior a la ejecución.
4. La validación de la cadena reproduce el ledger desde génesis, reejecuta transacciones, recalcula el state root de cada bloque y rechaza cualquier discrepancia.
5. El despliegue de contratos solo se permite cuando el hash de plantilla referenciado ya fue aprobado por el subsistema de auditoría on-chain.
6. Las plantillas aprobadas pueden luego ser desafiadas; un challenge sostenido revoca la aprobación y hace slashing a los aprobadores originales.

Esto crea dos capas de seguridad:

- integridad de datos mediante bloques encadenados, hashes, raíces de Merkle y state roots
- integridad de publicación mediante auditoría, challenge y revocación

## Arquitectura

Gressus está estructurado como un sistema DDD ligero con un único bounded context actual: `ledger`.

### Capa De Dominio

`internal/domain/ledger`

Este es el núcleo del protocolo. Contiene:

- entidades como `Transaction`, `Block` y `Contract`
- el aggregate root `Chain`
- value objects como `Address`, `AssetSymbol`, `Hash` y `TransactionType`
- el motor de transición de estado determinista
- reglas de ejecución de contratos
- reglas de validadores de auditoría, solicitudes de auditoría y challenges

### Capa De Aplicación

`internal/application/bootstrap`

Esta capa orquesta el caso de uso de demostración. Construye una cadena completa desde génesis hasta la aprobación auditada y la ejecución del contrato sin mezclar reglas del dominio dentro del servicio de aplicación.

### Capa De Infraestructura

`internal/infrastructure/persistence/mdbxstore`

Esta capa proporciona persistencia respaldada por MDBX para el aggregate `Chain`. Se mantiene fuera del dominio para que la persistencia no filtre preocupaciones de almacenamiento al comportamiento del protocolo.

### Capa De Entrega

`cmd/gressus`

La CLI es actualmente el adaptador principal. Abre un repositorio cuando es posible, carga o construye la demo chain, la valida e imprime la cadena resultante como JSON.

## Modelo Del Ledger

### Direcciones Y Activos

El prototipo actual usa direcciones normalizadas como cadenas y símbolos de activo en mayúsculas. Esto es intencionalmente simple en la Fase 0. El roadmap ya indica como siguiente paso un modelado más rico de direcciones e identidades.

### Transacciones

El modelo de transacción es explícito y tipado. La implementación actual soporta los siguientes tipos:

| Tipo de transacción | Propósito |
| --- | --- |
| `transfer` | Mover el balance de un activo entre direcciones |
| `mint` | Crear balance de un activo |
| `burn` | Destruir balance de un activo |
| `contract_deploy` | Desplegar una instancia de contrato desde una plantilla aprobada |
| `contract_call` | Ejecutar un método sobre un contrato existente |
| `audit_validator_register` | Registrar un validador de auditoría con stake en GRS y metadatos |
| `contract_audit_request` | Abrir una solicitud de auditoría para un hash de plantilla y versión de política |
| `contract_audit_attestation` | Registrar la aprobación o rechazo de un validador de auditoría |
| `contract_audit_challenge` | Desafiar una plantilla previamente aprobada |
| `contract_audit_challenge_attestation` | Registrar la aprobación o rechazo de un challenge |

Los IDs de transacción se derivan del payload de la transacción y no de metadatos mutables. En la implementación actual esto se hace hasheando un payload JSON normalizado. El roadmap incluye convertir la serialización canónica en un contrato público estable.

### Bloques

Cada bloque incluye:

- `index`
- `timestamp`
- `transactions` ordenadas
- `state_root`
- `merkle_root`
- `previous_hash`
- `nonce`
- `hash`

La regla actual de consenso bootstrap es una proof-of-work simple: el hash del bloque debe comenzar con un número de ceros hexadecimales igual a la dificultad configurada. Esto aporta una barrera de integridad para el prototipo, pero todavía no es un sistema completo de consenso de red.

### Chain

El aggregate `Chain` es responsable de:

- crear el bloque génesis
- minar nuevos bloques
- validar la cadena completa
- reproducir transiciones de estado
- resolver balances, contratos, validadores, solicitudes de auditoría, aprobaciones y challenges desde el estado comprometido

## Modelo De Estado Determinista

Una de las propiedades más importantes de Gressus es que la ejecución queda comprometida por state root.

El snapshot interno de estado rastrea:

- balances
- contratos desplegados
- validadores de auditoría registrados
- solicitudes de auditoría
- challenges de auditoría
- plantillas aprobadas

Después de aplicar las transacciones de un bloque, el sistema serializa una vista canónica de ese estado y la hashea en un `state_root`. Durante la validación, la cadena se reproduce bloque por bloque y cada `state_root` se recalcula. Si cualquier payload de transacción, transición de estado o resultado de contrato difiere, la validación falla.

Conceptualmente:

- `tx_id = sha256(normalized_transaction_payload)`
- `merkle_root = Merkle(tx_id...)`
- `state_root = sha256(normalized_state_snapshot)`
- `block_hash = sha256(normalized_block_payload)`

En la implementación actual, estos payloads normalizados se codifican como JSON estructurado con reglas deterministas de orden cuando es necesario, por ejemplo en parámetros de contratos, estado de contratos, listas de aprobadores y registros persistidos del estado.

## Modelo De Contratos Inteligentes

### Por Qué Contratos Basados En Plantillas

Gressus no ejecuta actualmente bytecode arbitrario ni lenguajes generales de scripting. En su lugar, enruta el despliegue y la ejecución a través de handlers integrados de plantillas. Esto ofrece varias ventajas:

- la lógica de ejecución es explícita y revisable
- el replay se mantiene determinista
- el costo de validación es más fácil de razonar
- la publicación puede quedar condicionada a la auditoría de un hash de plantilla concreto

Esta es una decisión deliberada de seguridad, no una omisión temporal.

### Modelo De Datos Del Contrato

Un contrato desplegado almacena:

- ID del contrato
- nombre de la plantilla
- hash de la plantilla
- propietario
- símbolo del activo
- balance actual
- entradas de estado del contrato
- timestamp de creación

### Reglas De Despliegue

Para desplegar un contrato:

- el desplegador debe referenciar un ID de contrato válido
- el nombre de la plantilla debe ser válido
- el hash de la plantilla debe ser un digest de 64 caracteres
- el hash de la plantilla debe estar aprobado por auditoría y no revocado
- cualquier monto inicial de fondeo se debita del desplegador y se acredita al balance del contrato

### Llamadas

Para invocar un contrato:

- el llamador referencia un ID de contrato existente
- el nombre del método debe ser válido
- el monto de la llamada debe ser cero
- el activo debe coincidir con el activo del contrato

Los métodos del contrato actualizan el estado del contrato y pueden transferir el balance propio del contrato según las reglas de la plantilla.

### Plantilla Integrada `escrow`

La primera plantilla integrada es `escrow`.

Parámetros de despliegue:

- `beneficiary` es obligatorio
- `arbiter` es opcional

Estado almacenado:

- `beneficiary`
- `arbiter` si existe
- `status`, inicialmente `open`

Métodos soportados:

- `release`
- `refund`

Modelo de autorización:

- el propietario del contrato puede actuar
- el árbitro opcional también puede actuar

Comportamiento:

- `release` transfiere el balance completo del contrato al beneficiario y marca el contrato como `released`
- `refund` transfiere el balance completo del contrato de vuelta al propietario y marca el contrato como `refunded`

Esta plantilla demuestra la filosofía pretendida: acotada, determinista y auditable.

## Capa De Auditoría On-Chain

La capa de auditoría es una de las características definitorias de Gressus. Convierte la publicación de contratos en un flujo on-chain de primera clase en lugar de asumir que la revisión de código ocurre totalmente fuera del sistema.

### Registro De Validadores De Auditoría

Un validador de auditoría debe enviar una transacción `audit_validator_register` que:

- haga stake de al menos `10,000 GRS`
- publique un dominio `https://`
- incluya una prueba KYC con:
  - provider
  - subject hash
  - credential hash
  - timestamp de expiración

La cadena impone varias restricciones:

- el validador debe tener suficiente GRS para bloquear el stake
- la prueba KYC no debe estar vencida al registrarse
- el subject hash de KYC debe ser único
- el credential hash de KYC debe ser único
- el dominio público debe ser único

De forma importante, la cadena solo almacena referencias hash de KYC y metadatos, no datos personales sin procesar.

### Solicitudes De Auditoría

Para solicitar aprobación de publicación para una plantilla de contrato, un solicitante envía `contract_audit_request` con:

- nombre de plantilla
- hash de plantilla
- versión de política
- fee en GRS

Constantes actuales del protocolo:

| Parámetro | Regla actual |
| --- | --- |
| Aprobaciones de auditoría requeridas | 10 |
| Stake mínimo del validador | 10,000 GRS |
| Fee mínimo de auditoría | 10 GRS |
| Fee de auditoría en la demo bootstrap | 1,000 GRS |

El fee se debita cuando se abre la solicitud. La solicitud permanece pendiente hasta que reúne suficientes aprobaciones o ya no puede tener éxito matemáticamente.

### Attestations De Auditoría

Los validadores registrados pueden enviar transacciones `contract_audit_attestation`.

Cada attestation incluye:

- el ID de la solicitud
- `approved = true` o `false`
- un report hash

Reglas impuestas por la cadena:

- el validador debe estar registrado
- el stake del validador debe seguir cumpliendo el mínimo
- el registro KYC del validador debe seguir siendo válido en el momento de la attestation
- un validador solo puede attestar una vez por solicitud
- la solicitud debe seguir pendiente

### Regla De Aprobación Y Alcanzabilidad De Quórum

Una plantilla solo queda aprobada tras `10` attestations positivas para el mismo hash de plantilla.

La solicitud se rechaza únicamente cuando los validadores elegibles restantes ya no pueden producir el total de aprobaciones requerido. En otras palabras, el protocolo no rechaza solo porque exista una attestation negativa; rechaza cuando el éxito se vuelve inalcanzable.

Este matiz importa:

- con exactamente 10 validadores elegibles, un solo rechazo hace imposible la aprobación
- con más de 10 validadores elegibles, una solicitud puede seguir pendiente incluso después de algunos rechazos

### Recompensas De Auditoría

Los fees de auditoría se pagan de forma incremental a los validadores que attestan.

Regla actual de recompensa:

- recompensa por attestation = `request_fee / 10`

En la demo bootstrap, el fee de auditoría es `1,000 GRS`, así que cada uno de los 10 validadores aprobadores recibe `100 GRS`.

### Registro De Plantilla Aprobada

Cuando la aprobación tiene éxito, el estado almacena:

- nombre de la plantilla
- hash de la plantilla
- versión de política
- ID de la solicitud de origen
- timestamp de aprobación
- lista ordenada de direcciones de validadores aprobadores
- campos de estado de revocación

El despliegue de contratos consulta este estado antes de permitir la publicación.

## Challenge, Revocación Y Slashing

La aprobación no es definitiva para siempre. Gressus permite desafiar on-chain plantillas previamente aprobadas.

### Apertura De Un Challenge

Una transacción `contract_audit_challenge` incluye:

- nombre de la plantilla
- hash de la plantilla
- evidence hash
- fee del challenge

Constantes actuales del protocolo:

| Parámetro | Regla actual |
| --- | --- |
| Aprobaciones requeridas para el challenge | 10 |
| Fee mínimo del challenge | 10 GRS |
| Fee del challenge en la demo bootstrap | 1,000 GRS |
| Slash por validador aprobador | 1,000 GRS |

Solo puede existir un challenge pendiente al mismo tiempo para un hash de plantilla aprobado determinado.

### Attestations De Challenge

Los validadores envían `contract_audit_challenge_attestation` con:

- ID del challenge
- aprobación o rechazo
- report hash

Las reglas de elegibilidad reflejan las attestations de auditoría:

- el validador debe estar registrado
- el stake debe cumplir el mínimo
- el KYC debe seguir siendo válido
- una attestation por validador y por challenge

### Resultado De Un Challenge Sostenido

Si un challenge reúne `10` attestations positivas:

- la aprobación original se marca como revocada
- la revocación queda ligada al ID del challenge
- a cada aprobador original se le aplica slashing de hasta `1,000 GRS`
- el challenger recibe el colateral total slasheado

Los attesters del challenge también reciben pago desde el fee del challenge usando la misma regla `fee / 10`.

### Resultado De Un Challenge Rechazado

Igual que con las solicitudes de auditoría, un challenge permanece pendiente mientras el éxito siga siendo matemáticamente alcanzable. Solo se rechaza cuando el conjunto restante de validadores elegibles ya no puede producir las aprobaciones requeridas.

### Alcance De La Revocación

La revocación impide nuevos despliegues que dependan de la aprobación revocada de esa plantilla.

La implementación actual **no** deshace, congela ni destruye automáticamente los contratos que ya fueron desplegados antes de la revocación. Esa es una limitación intencional e importante de entender en la etapa actual.

## Modelo De Activo Y Económico

El ledger usa actualmente `GRS` como activo del protocolo en el flujo bootstrap.

### Roles Económicos Actuales De GRS

`GRS` se utiliza para:

- balances de cuentas
- colateral de stake de validadores
- fees de solicitudes de auditoría
- fees de challenges
- pagos de recompensas a validadores
- fondeo de contratos
- transferencias de slashing a challengers

### Lo Que Todavía No Está Cerrado

El repositorio actual **no** define todavía una política monetaria final, por ejemplo:

- suministro máximo fijo
- calendario de emisión
- esquema de rendimiento por staking
- política de emisión gobernada por gobernanza
- política de quema de fees

`mint` y `burn` existen como tipos de transacción del protocolo, pero la capa de política sobre quién puede mintear, con qué autoridad y bajo qué reglas de emisión todavía no está formalizada en el código actual. En la práctica, el mint de génesis se usa para bootstrap de balances en tests y en la demo.

## Persistencia Y Operación Del Nodo

### Runtime De CLI

Ejecutar `go run ./cmd/gressus` lanza el flujo bootstrap de aplicación e imprime la cadena validada resultante como JSON.

### Abstracción De Repositorio

La aplicación depende de una interfaz `ChainRepository` con `Load` y `Save`, manteniendo la persistencia detrás de un borde del dominio.

### Almacenamiento MDBX

Cuando hay CGO y un compilador nativo compatible, Gressus usa persistencia MDBX. El adaptador MDBX:

- almacena metadatos de cadena por separado de los bloques
- indexa bloques por altura
- mantiene un índice de hash de bloque a altura
- valida la cadena antes de guardar
- escribe las actualizaciones de forma transaccional

Esto da al proyecto una vía realista de persistencia sin acoplar la lógica del protocolo al motor de almacenamiento.

### Modo Portátil

Cuando MDBX no está disponible, la aplicación cae en ejecución portátil sin persistencia nativa. Esto mantiene utilizable la demo y los tests mientras la capa de almacenamiento madura.

### Cobertura De Plataforma

El repositorio ya incluye flujos MDBX para Linux y Windows, además de rutas portátiles sin CGO, para reducir el riesgo de deriva específica por plataforma.

## Modelo De Seguridad

### Propiedades De Seguridad Actuales

El prototipo implementado ya impone varias propiedades importantes:

- los montos se modelan como enteros sin signo, no como números de punto flotante
- los IDs de transacción se derivan de payloads normalizados
- los bloques están enlazados por hash
- las raíces de Merkle comprometen el conjunto ordenado de transacciones
- los state roots comprometen el estado determinista posterior a la ejecución
- la validación de la cadena reejecuta desde génesis
- la ejecución de contratos es determinista y basada en plantillas
- la publicación auditada queda vinculada a un hash concreto de plantilla
- los validadores deben bloquear colateral antes de participar
- la unicidad del validador se comprueba mediante restricciones de dominio y hashes KYC
- no se almacenan datos KYC sin procesar on-chain
- las plantillas aprobadas inseguras pueden revocarse y a sus aprobadores se les puede aplicar slashing

### Limitaciones Actuales Y Riesgos Abiertos

El sistema sigue siendo un prototipo e intencionalmente está incompleto. Las limitaciones más importantes hoy son:

- todavía no hay firmas Ed25519
- todavía no hay nonces de cuenta ni protección contra replay
- las direcciones siguen siendo cadenas normalizadas y no objetos de identidad más ricos
- la serialización canónica es determinista en la práctica, pero todavía no está formalizada como contrato público del protocolo
- todavía no hay mempool
- todavía no hay API RPC
- todavía no hay networking peer-to-peer
- todavía no existe una interfaz final de consenso, ciclo de vida de validadores o lógica de fork-choice
- el uso actual de proof-of-work es un mecanismo local de integridad, no un diseño de consenso productivo de red
- los contratos ya desplegados no se remedian automáticamente tras una revocación de aprobación
- la confianza en el proveedor KYC off-chain y en la producción de reportes de auditoría sigue siendo externa a la cadena

Estas no son suposiciones ocultas; son el foco explícito de las próximas fases del roadmap.

## Flujo De Demo Bootstrap

El servicio de aplicación actual demuestra todo el ciclo de vida del ledger en un escenario compacto de seis bloques:

1. El bloque génesis mintea GRS para la tesorería y para 10 futuros validadores de auditoría.
2. Un segundo bloque registra a los 10 validadores de auditoría, cada uno con stake de `10,000 GRS`.
3. Un tercer bloque incluye una transferencia regular más una solicitud de auditoría para el hash de la plantilla `escrow`.
4. Un cuarto bloque registra 10 attestations positivas de auditoría, aprobando la plantilla.
5. Un quinto bloque despliega `demo-escrow` fondeado con `2,500 GRS`.
6. Un sexto bloque llama a `release`, enviando el balance del escrow a `merchant-1`.

Esto importa porque Gressus no es solo un diagrama o un documento de roadmap. El repositorio ya contiene un flujo de referencia ejecutable y cubierto por tests que ejercita el diseño desde génesis hasta la ejecución auditada de contratos.

## Roadmap

El roadmap está organizado en cuatro fases futuras después del hito bootstrap actual.

### Fase 0: Functional Bootstrap

Implementado hoy:

- bounded context del ledger orientado a DDD
- servicio bootstrap de aplicación
- adaptador CLI
- tests de validación de cadena y detección de manipulación
- flujo determinista de Merkle y state root
- despliegue y ejecución de contratos
- aprobación de auditoría on-chain
- challenge, revocación y slashing
- adaptador de repositorio MDBX
- scaffolding de CI con formato, vet, vulnerabilidades y checks de plataforma

### Fase 1: Cryptographic Integrity

Planificado a continuación:

- claves wallet Ed25519 y transacciones firmadas
- protección contra replay mediante nonces de cuenta
- serialización canónica como contrato público estable
- fuzz testing para validación de transacciones y bloques
- value objects de dirección más ricos

### Fase 2: Node Foundations

Planificado:

- interfaces de repositorio para una persistencia más amplia de la cadena
- almacenamiento persistente de bloques y metadatos como capacidad más general del nodo
- validación de mempool y ordenamiento determinista
- endpoints RPC de lectura para bloques, transacciones y estado de cadena
- tests de integración que inicien un proceso local de nodo

### Fase 3: Consensus And Networking

Planificado:

- interfaz explícita de consenso
- modelo de ciclo de vida de validadores
- descubrimiento de peers y gossip
- estrategia de fork-choice y finality
- tests adversariales para peers malformados y bloques inválidos

### Fase 4: Release Maturity

Planificado:

- ramas `main` y `develop` protegidas con checks requeridos
- tags de release firmados
- publicación de checksums y artefactos SBOM
- entornos de despliegue para staging y producción

## Posicionamiento Estratégico

Gressus se entiende mejor como un prototipo de ledger de publicación de contratos de alta seguridad y no como una cadena de propósito general.

Sus diferenciadores actuales son:

- ejecución determinista comprometida por state root
- contratos basados en plantillas en lugar de lógica abierta de VM
- un flujo de publicación on-chain vinculado a hashes de plantilla
- revocación posterior a la aprobación y slashing para auditorías fallidas
- un codebase ya organizado para evolucionar hacia una arquitectura más completa de nodo

Esto hace que Gressus sea especialmente interesante para dominios donde la seguridad de contratos, la trazabilidad de auditoría y el replay determinista importan más que la programabilidad irrestricta.

## Conclusión

Gressus ya demuestra en código una tesis coherente de protocolo:

- una blockchain debe comprometer tanto los datos como el estado ejecutado
- la publicación de contratos debe ser gobernada, auditable y desafiable
- las plantillas deterministas pueden reducir el riesgo de consenso
- el comportamiento sensible a seguridad debe vivir en el modelo de dominio y no en procesos informales

El sistema actual sigue siendo un prototipo y el roadmap reconoce abiertamente las piezas faltantes de criptografía, networking y madurez de release. Pero la base es real: el ledger corre, valida, persiste, ejecuta contratos, paga a participantes de auditoría y revoca aprobaciones inseguras de plantillas mediante transiciones de estado on-chain.

Esa combinación de determinismo implementado y evolución claramente escalonada es el núcleo de Gressus.
