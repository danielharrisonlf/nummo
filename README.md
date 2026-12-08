# Nummo

> Nummo — antes chamado FinFlow. Quem já usava não precisa fazer nada: os dados, as variáveis `FINFLOW_*`, os links de download antigos e o app no navegador continuam funcionando (veja [Vindo do FinFlow](#vindo-do-finflow)).

Controle financeiro pessoal **gratuito, de código aberto (MIT) e local**: contas, cartões com faturas e parcelas, projeção do saldo dia a dia, compromissos, limite mensal, metas e reserva de emergência, desejos, investimentos, dívidas, patrimônio e importação/exportação de planilhas. Roda no seu computador, com **os seus dados num arquivo SQLite seu** e um **assistente opcional** que usa a sua chave da API do Claude (sem chave, ele fica desligado e todo o resto funciona). Sem conta e sem nuvem.

## Rodar no seu computador

Três caminhos, o mesmo Nummo (API, interface web, CLI e MCP num binário só):

| Caminho | Para quem | Precisa de |
| --- | --- | --- |
| [Executável](#executável) | quem quer só usar | nada: baixe e abra |
| [Código-fonte](#código-fonte-pnpm-start) | quem quer ler, mudar ou compilar | Go 1.26+, Node 22.12+ e pnpm (Corepack) |
| [Docker](#docker) | quem já usa Docker | Docker com Compose |

### Executável

Baixe o arquivo do seu sistema (sempre a versão mais recente):

| Sistema | Download |
| --- | --- |
| Windows (64 bits) | [nummo-windows-amd64.zip](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-windows-amd64.zip) |
| Windows (ARM) | [nummo-windows-arm64.zip](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-windows-arm64.zip) |
| macOS (Apple Silicon, M1 ou mais novo) | [nummo-darwin-arm64.tar.gz](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-darwin-arm64.tar.gz) |
| macOS (Intel) | [nummo-darwin-amd64.tar.gz](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-darwin-amd64.tar.gz) |
| Linux (x64) | [nummo-linux-amd64.tar.gz](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-linux-amd64.tar.gz) |
| Linux (ARM64) | [nummo-linux-arm64.tar.gz](https://github.com/danielharrisonlf/nummo/releases/latest/download/nummo-linux-arm64.tar.gz) |

Os hashes SHA-256 estão em [`checksums.txt`](https://github.com/danielharrisonlf/nummo/releases/latest/download/checksums.txt). Todas as versões ficam em [Releases](https://github.com/danielharrisonlf/nummo/releases).

#### Instalar pelo terminal

macOS e Linux (instala em `~/.local/bin`):

```bash
curl -fsSL https://raw.githubusercontent.com/danielharrisonlf/nummo/main/scripts/install.sh | sh
```

Windows, no PowerShell (instala em `%LOCALAPPDATA%\Nummo` e adiciona ao PATH do usuário):

```powershell
irm https://raw.githubusercontent.com/danielharrisonlf/nummo/main/scripts/install.ps1 | iex
```

Os dois scripts conferem o SHA-256 e aceitam `NUMMO_VERSION=v0.2.0` para fixar uma versão e `NUMMO_INSTALL_DIR` para outro destino. No Windows, `NUMMO_NO_PATH=1` não altera o PATH.

#### Primeira execução

- **Windows**: extraia o `.zip` e dê dois cliques em `nummo.exe`. O servidor sobe e o navegador abre http://localhost:3333. Se aparecer “O Windows protegeu o computador”, clique em **Mais informações → Executar assim mesmo** (o binário ainda não é assinado).
- **macOS**: extraia, libere o binário baixado com `xattr -d com.apple.quarantine nummo` e rode `./nummo`.
- **Linux**: extraia e rode `./nummo`.

Sem argumentos, o `nummo` inicia o servidor e abre o navegador (`NUMMO_NO_BROWSER=1` desativa a abertura). Se a porta 3333 estiver ocupada por outro programa, ele usa a próxima livre e mostra o endereço; se já houver um Nummo rodando, só abre o navegador. Para conhecer o app com dados de exemplo:

```bash
nummo serve --seed      # cria contas, cartões e 3 meses de lançamentos se o banco estiver vazio
```

Para parar, feche a janela do Nummo ou pressione `Ctrl+C` no terminal. `nummo version` mostra a versão instalada.

### Código-fonte (`pnpm start`)

Requisitos: [Go 1.26+](https://go.dev/dl/), [Node 22.12+](https://nodejs.org/pt/download) e pnpm pelo Corepack (`corepack enable`; no Node 25+, `npm install -g corepack` antes).

```bash
git clone https://github.com/danielharrisonlf/nummo
cd nummo
pnpm install
pnpm start
```

O `pnpm start` ([`scripts/start.mjs`](scripts/start.mjs)) confere os requisitos com mensagens e links de instalação, roda `pnpm install` se faltar `node_modules`, compila o web (embutido no binário via `go:embed`) e o Go **só quando os fontes mudaram**, e abre o Nummo como no duplo clique: porta livre a partir da 3333 e navegador aberto. O binário fica em `./nummo` (`nummo.exe` no Windows).

| Comando | O que roda |
| --- | --- |
| `pnpm start` | `nummo` (modo duplo clique) |
| `pnpm start -- --seed` | `nummo seed` (dados de exemplo, só se o banco estiver vazio) e depois `nummo` |
| `pnpm start -- --port 4000 --lan` | outras flags vão para `nummo serve` (sem escolher porta nem abrir o navegador) |
| `pnpm start -- resumo` | um comando vira `nummo resumo` (qualquer comando da [CLI](#cli)) |

Variáveis úteis: `NUMMO_DB_PATH` (arquivo do banco; por padrão o mesmo do executável), `API_PORT`, `NUMMO_NO_BROWSER=1`, `NUMMO_REBUILD=1` (recompila tudo) e `ANTHROPIC_API_KEY` (assistente opcional). O `.env` é opcional (`cp .env.example .env`). Para desenvolver com hot-reload, veja [Desenvolvimento](#desenvolvimento) e o [CONTRIBUTING.md](CONTRIBUTING.md); `pnpm build` só compila (web + binário) e `pnpm release` gera os pacotes das 6 plataformas ([docs/release.md](docs/release.md)).

### Docker

Sem Go nem Node na máquina, com o [`Dockerfile`](Dockerfile) multi-stage (Node → Go → Alpine, usuário não-root, ~50 MB):

```bash
git clone https://github.com/danielharrisonlf/nummo
cd nummo
docker compose up -d                  # Nummo em http://localhost:3333
```

- **Dados**: o banco fica em `/data/finflow.db`, no volume `finflow_data` (os dois mantêm o nome de antes do Nummo, para quem atualiza continuar com os mesmos dados). `docker compose down` preserva o volume (`down -v` apaga). Backup: `docker compose cp app:/data/finflow.db ./nummo-backup.db` (com o app parado ou num momento sem uso).
- **Porta e rede**: publicada só em `127.0.0.1:3333`. Mude com `NUMMO_PORT=4000`; para abrir na rede de casa use `NUMMO_BIND=0.0.0.0` **e** defina `NUMMO_PASSWORD` (passa a exigir login).
- **Assistente** (opcional): passe a chave da API do Claude no ambiente (`ANTHROPIC_API_KEY=sk-ant-... docker compose up -d` ou num `.env` ao lado do `docker-compose.yaml`) ou salve-a em **Configurações → Assistente (IA)**. Sem chave, o recurso fica desativado.
- **Saúde**: healthcheck em `/api/health` (`docker compose ps` mostra `healthy`).
- **PostgreSQL** continua opcional: `docker compose --profile postgres up -d db`.

### Onde ficam os seus dados

Num único arquivo SQLite, na pasta de configuração do usuário (no Docker, no volume `finflow_data`):

| Sistema | Arquivo |
| --- | --- |
| Windows | `%AppData%\nummo\nummo.db` |
| macOS | `~/Library/Application Support/nummo/nummo.db` |
| Linux | `~/.config/nummo/nummo.db` |

Para fazer backup, copie o arquivo com o Nummo fechado. Para usar outro local, defina `NUMMO_DB_PATH` (veja a tabela completa em [Onde fica o banco SQLite](#onde-fica-o-banco-sqlite)). `serve` e `mcp` mostram no terminal o caminho do banco em uso.

### Vindo do FinFlow

O Nummo antes se chamava FinFlow (até a 0.6.1). Ao atualizar:

- **Dados**: sem `NUMMO_DB_PATH`/`FINFLOW_DB_PATH` nem `DATABASE_URL`, a primeira execução move a pasta `finflow` para `nummo` e renomeia `finflow.db` (com `-wal` e `-shm`) para `nummo.db`, na mesma pasta de configuração. Feche o FinFlow antes: se os arquivos estiverem em uso (comum no Windows), o Nummo usa a pasta antiga nessa execução, avisa no terminal e tenta de novo na próxima. Nada é apagado. Um caminho explícito no `.env` continua valendo como está.
- **Variáveis**: os nomes novos são `NUMMO_*`; cada `FINFLOW_*` antiga ainda vale quando a nova correspondente não está definida.
- **Executável e MCP**: os instaladores fazem o comando `finflow` (ou o `finflow.exe` da instalação antiga) abrir o Nummo, então atalhos e configurações de MCP antigas continuam funcionando. Os pacotes `finflow-<sistema>-<arquitetura>` seguem publicados em cada release, com o mesmo conteúdo dos `nummo-*`.
- **API**: o cabeçalho do espaço passou a ser `X-Nummo-Space`; o antigo `X-FinFlow-Space` continua aceito.
- **Docker**: o volume `finflow_data` e o arquivo `/data/finflow.db` mantêm o nome; `git pull` e `docker compose up -d --build` na mesma pasta seguem usando os mesmos dados.
- **Navegador**: os dados do app em `/app/` continuam no mesmo lugar (OPFS) e as preferências salvas (tema, espaço ativo, privacidade, histórico do assistente) são mantidas.

## Experimentar no navegador

Abra **https://nummo-app.vercel.app/app/** no computador ou no celular. É o Nummo completo, sem cadastro e sem baixar nada; para ter um ícone e abrir em tela cheia, use **Instalar app** (Chrome/Edge) ou **Adicionar à Tela de Início** (Safari).

- **Onde ficam os dados**: no próprio navegador, no aparelho em que você usa (armazenamento do site, OPFS). Nada vai para um servidor: a API do Nummo roda dentro da página, compilada para WebAssembly, com o mesmo banco SQLite do programa. A única exceção são as perguntas ao assistente, que vão direto do navegador para a API do Claude com a sua chave.
- **Primeira vez**: escolha **Começar do zero**, **Explorar com dados de exemplo** ou **Restaurar um backup (.db)**.
- **Backup**: em **Configurações → Dados neste navegador**, faça um `.db` por espaço ou um `.zip` com todos. Limpar os dados de sites do navegador apaga o Nummo, então mantenha um backup recente. A mesma tela pede **armazenamento persistente** (o navegador deixa de apagar os dados sozinho quando falta espaço).
- **Levar para o app instalado e vice-versa**: o formato do banco é o mesmo. Um backup `.db` do navegador abre no programa (substitua o `nummo.db`, veja [Onde ficam os seus dados](#onde-ficam-os-seus-dados)); em **Trazer dados do app instalado**, escolha o `nummo.db` do computador para usar no navegador.
- **Uma aba por vez**: o banco aceita uma conexão. Se o Nummo já estiver aberto em outra aba, a nova mostra **Usar aqui**.
- **Offline**: depois do primeiro carregamento, o app abre sem internet (service worker). Quando sai uma versão nova, aparece **Nova versão disponível — Recarregar**.
- **O que fica só no programa instalado**: rede local com QR code, MCP (stdio/HTTP), bot do Telegram e prévia de links em Desejos (o navegador bloqueia ler outros sites).
- **Navegadores**: Chrome, Edge, Firefox e Safari atuais. Em janela anônima/privada o navegador pode não guardar os dados; nesse caso o app avisa.

## O que o Nummo faz

- **Contas e cartões**: saldos, transferências, faturas com fechamento e vencimento, compras parceladas e a composição de cada fatura (parcelas, assinaturas, compras avulsas). Despesa e receita de mesmo valor entre contas suas viram transferência com um clique.
- **Projeção do saldo dia a dia** com faixas de cor (do folgado ao muito negativo), menor saldo nos próximos 30 dias e quanto dá para guardar até a próxima entrada.
- **Quanto posso gastar hoje e ritmo do mês**: o que sobra do limite dividido pelos dias restantes (ou o menor saldo projetado, sem limite), com o gasto acumulado comparado ao mês anterior.
- **Posso comprar?**: simula uma compra à vista ou parcelada no cartão sobre a projeção e responde “cabe”, “com cuidado” ou “melhor esperar”, com a data em que caberia.
- **Compromissos e assinaturas**: contas fixas, receitas recorrentes e parcelas dos próximos meses; cobranças repetidas são detectadas no histórico, com aviso de aumento de preço.
- **Alertas e dicas**: orçamento perto do limite, fatura ou conta vencendo, saldo que vai ficar negativo, reserva baixa, meta atrasada e outros, num sino com contador.
- **Tags**: marque lançamentos (viagem, reforma...) e veja o gasto por tag, além das categorias.
- **Fluxo de caixa**: mês a mês em regime de caixa (compra no cartão no mês do vencimento da fatura) ou de competência.
- **Fixo / Cortável / Variável**: cada categoria tem um tipo de gasto, com sugestões de onde dá para cortar.
- **Orçamentos, metas com modelos e reserva de emergência** (6 meses de custo de vida, ou 12 com dependentes).
- **Desejos**: lista de compras por prioridade, com prévia do link do produto e a data em que cada item cabe no saldo.
- **Investimentos**: posições por tipo e instituição, aportes, resgates, rentabilidade e alocação.
- **Dívidas e financiamentos**: parcelas (Price), saldo devedor, juros restantes e estratégia de quitação avalanche ou bola de neve.
- **Evolução do patrimônio**: contas + investimentos − dívidas no fim de cada mês.
- **11 calculadoras**: alugar ou comprar, carro ou app de transporte, juros compostos, pequenos gastos, 13º salário, reserva de emergência, independência financeira, quitar dívidas, Price × SAC, à vista ou parcelado, CDB × poupança.
- **Automações**: regras que categorizam (e marcam com tag) lançamentos e importações pela descrição.
- **Visão do ano**: entradas, saídas, performance e economia mês a mês.
- **Planilhas**: importa a planilha diária (Entrada · Saída · Diário · Saldo), Excel/CSV e extrato OFX; exporta uma pasta `.xlsx` anual com fórmulas vivas, saldo diário colorido e aba Economia.
- **Busca e privacidade**: paleta de comandos (Ctrl+K / ⌘K) e modo que oculta os valores na tela.
- **No celular, sem nuvem**: modo rede local e app instalável (PWA). Veja [No celular](#no-celular-rede-local--app).
- **Assistente “Pergunte ao Nummo”** (opcional) com a sua chave da API do Claude; lê foto ou PDF de comprovante. Sem chave, fica desligado e fora do menu. Também no terminal: `nummo perguntar`. Veja [Assistente](#assistente-pergunte-ao-nummo).
- **CLI, servidor MCP** (stdio e HTTP), **API pessoal** e **bot do Telegram**, no mesmo binário.

### No celular (rede local + app)

O Nummo continua rodando no computador; o celular só acessa pela rede de casa. Nada passa por servidor externo.

1. Defina uma senha (obrigatória no modo rede local) e inicie com `--lan`:

   ```bash
   NUMMO_PASSWORD='uma senha forte' nummo serve --lan    # ou NUMMO_LAN=1
   ```

   No Windows (PowerShell): `$env:NUMMO_PASSWORD = 'uma senha forte'; nummo serve --lan`. Sem `NUMMO_PASSWORD`, o `--lan` se recusa a iniciar.
2. O terminal e **Configurações → API e MCP** mostram os endereços da rede (`http://192.168.x.x:3333`) e um QR code. Abra no celular conectado ao mesmo Wi-Fi e entre com a senha.
3. Instale como app: no Android (Chrome), menu **⋮ → Instalar app**; no iPhone (Safari), **Compartilhar → Adicionar à Tela de Início**. O app guarda só a interface; os dados continuam no computador, que precisa estar ligado com o Nummo aberto.

Sem `--lan`, o servidor escuta só em `127.0.0.1` (acessível apenas no próprio computador).

### Assistente (Pergunte ao Nummo)

O assistente é **opcional**. Ele responde perguntas como “Posso fazer uma viagem?” consultando sua projeção, limites, compromissos e metas, e lê a foto (ou o PDF) de um comprovante para preencher um lançamento. Ele usa a API do Claude, da Anthropic, com **a sua própria chave**:

- defina `ANTHROPIC_API_KEY` antes de iniciar o Nummo (`ANTHROPIC_API_KEY=sk-ant-... nummo serve`; também valem `ANTHROPIC_AUTH_TOKEN` e o perfil do `ant auth login`), ou
- cole a chave em **Configurações → Assistente (IA)**. Ela fica no seu banco local e nunca é devolvida à interface. A chave do ambiente tem precedência e não pode ser removida pela interface.

Crie a chave em [console.anthropic.com](https://console.anthropic.com/).

**Sem chave, o recurso fica desativado**: o item “Assistente” não aparece no menu nem na busca (⌘K/Ctrl K), não há anexo de comprovante, e todo o resto funciona, inclusive o simulador “Posso comprar?” (Projeção e Desejos) e as calculadoras. O único lugar para ativar é **Configurações → Assistente (IA)**.

**Custo**: o Nummo é gratuito; o uso da API é cobrado pela Anthropic na sua conta, conforme o volume de perguntas.

#### Pelo terminal

```bash
nummo perguntar "Posso comprar um celular de R$ 2.000 em 10x?"
nummo perguntar "Lança 45,90 de mercado hoje no Nubank" --confirmar
nummo --api http://192.168.0.10:3333 perguntar "Onde estou gastando mais?"
```

A resposta chega em streaming, com as consultas do assistente em cinza. Propostas de escrita são listadas e só gravadas com `--confirmar` ou respondendo `s` à pergunta no terminal; em scripts (entrada que não é terminal), nada é gravado sem `--confirmar`. Sem chave, o comando avisa que o assistente está desativado e como ativar, e sai com código diferente de 0.

API: `GET /api/ai/status` (`{ configured, source: "ENV" | "SETTINGS" | null, model, receiptSupported }`), `PUT /api/ai/key` (`{ apiKey }`; `null` remove), `POST /api/ai/chat` (SSE), `POST /api/ai/receipt`. Sem chave, o chat e a leitura de comprovantes respondem `412` com a instrução em português.

**Privacidade**: só as mensagens do assistente (com os dados que ele consultar para responder) e os comprovantes que você enviar vão para a API do Claude. Qualquer escrita (registrar despesa, criar compromisso, guardar numa meta, adicionar desejo) vira uma proposta que só é salva depois que você confirma na tela. O histórico da conversa fica no seu navegador.

---

## Desenvolvimento

### Stack

| Camada | Tecnologia |
| --- | --- |
| Binário único (`cmd/nummo`) | Go 1.26 (`net/http`, Cobra), API REST + Web embutida + CLI + MCP (stdio e HTTP) + assistente (API do Claude) |
| Banco de dados (`internal/db`) | **SQLite** embutido (`modernc.org/sqlite`, pure Go, zero CGO/Docker) por padrão; **PostgreSQL** opcional (`pgx/v5`) via `DATABASE_URL` |
| Planilhas (`internal/spreadsheet`) | `excelize/v2` para `.xlsx`; leitores de CSV e OFX |
| Web (`apps/web`) | React 19, Vite 8, Tailwind v4, Radix UI, TanStack Query, React Hook Form |
| Contratos web (`packages/contracts`) | Schemas Zod e tipos compartilhados no frontend |
| Testes | `go test ./...` (domínio, API, CLI e MCP), Playwright (desktop + mobile) |

### Frontend com hot-reload

```bash
pnpm dev:api              # API Go em http://localhost:3333
pnpm dev:web              # Vite dev server em http://localhost:5273
```

A landing pública fica em `/inicio` (fonte em `apps/web/src/components/landing/`) e é publicada à parte; veja [docs/landing-themes.md](docs/landing-themes.md).

### Usar PostgreSQL (opcional)

```bash
docker compose --profile postgres up -d db
```

E defina `DATABASE_URL="postgresql://finflow:finflow@localhost:5435/finflow?schema=public"` no `.env` (usuário e banco mantêm o nome de antes do Nummo, o mesmo do volume `finflow_pgdata`). O schema é aplicado automaticamente no boot. O parâmetro `schema` (formato do Prisma) é traduzido para `search_path`, e a sessão roda sempre em UTC.

### Onde fica o banco SQLite

| `NUMMO_DB_PATH` | Arquivo usado |
|---|---|
| caminho absoluto | o próprio caminho |
| relativo, definido no `.env` | relativo à pasta do `.env` (o `.env.example` usa `nummo.db` → raiz do projeto) |
| relativo, definido no ambiente | relativo ao diretório atual |
| não definido | `os.UserConfigDir()/nummo/nummo.db` (`%AppData%\nummo` no Windows, `~/Library/Application Support/nummo` no macOS, `~/.config/nummo` no Linux) |

Assim, `nummo mcp` iniciado por um host MCP em outro diretório não cria um banco vazio por engano. `FINFLOW_DB_PATH` (nome antigo) vale quando `NUMMO_DB_PATH` não está definida; sem nenhuma das duas, a pasta antiga `finflow` é migrada para `nummo` (veja [Vindo do FinFlow](#vindo-do-finflow)).

### Fuso horário

"Hoje" e o mês corrente seguem `America/Sao_Paulo` por padrão (sobrescreva com `NUMMO_TZ`, por exemplo `NUMMO_TZ=UTC`). As datas gravadas continuam `YYYY-MM-DD`, e os timestamps internos ficam em UTC.

### Nummo no navegador (build e testes)

O app em `/app/` é o mesmo frontend com `VITE_NUMMO_RUNTIME=browser`: `api.ts`, `ai.ts` e os downloads usam `runtimeFetch` (`apps/web/src/runtime/client.ts`), que fala com um worker onde roda `cmd/nummo-wasm` (Go → WebAssembly) sobre `@sqlite.org/sqlite-wasm`. Contrato em [docs/browser-runtime-contract.md](docs/browser-runtime-contract.md).

```bash
pnpm build:browser               # build:wasm + vite build --mode browser → apps/web/dist-browser (base /app/)
pnpm --filter @nummo/web preview:browser   # http://localhost:5274/app/
pnpm test:e2e:browser            # Playwright contra o dist-browser: primeira vez, exemplo, lançamento, xlsx, backup/restaurar, outra aba, offline
```

O build embutido no binário (`pnpm build:web`) não muda e não leva o runtime do navegador. Publicação do pacote público em [docs/release.md](docs/release.md#site-público-landing--app-no-navegador).

### Verificação

```bash
gofmt -l cmd internal     # deve sair vazio
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@2025.1.1 ./...
go test ./...             # unidade + integração (store, service, API, CLI, MCP) em SQLite

# A mesma suíte também em PostgreSQL (cada teste usa um schema descartável):
docker compose --profile test up -d db_test
NUMMO_TEST_DATABASE_URL="postgres://nummo:nummo@localhost:5434/nummo_test?sslmode=disable" go test ./...
```

O CI roda tudo isso com `-race` e um serviço PostgreSQL, além de `go mod tidy -diff`.

```bash
pnpm lint                 # Biome (frontend/contratos/scripts)
pnpm typecheck            # TypeScript (web/contracts)
pnpm build                # build completo (web + binário único Go)
pnpm test:e2e             # Playwright (desktop + Pixel 7)
pnpm release              # pacotes das 6 plataformas em dist/release/
```

### Regras de domínio

- Dinheiro trafega sempre em **centavos inteiros**. Datas de domínio são `YYYY-MM-DD`; "hoje" segue `NUMMO_TZ` (padrão `America/Sao_Paulo`).
- **Saldo da conta** = saldo inicial + soma das transações confirmadas. Pendentes não afetam o saldo.
- **Transferência** cria duas pernas com o mesmo `transferGroupId` numa transação de banco. Excluir uma perna exclui o par.
- **Compra no cartão**: entra na fatura cujo fechamento é posterior à data da compra; no dia do fechamento já cai na próxima. Uma compra em N parcelas cria N lançamentos, um em cada fatura, e o resto da divisão vai para as primeiras parcelas.
- **Fatura**: o status `PAID` é persistido. `OPEN` e `CLOSED` são derivados da data de fechamento. O pagamento debita a conta e marca a fatura numa única transação; excluir o pagamento reabre a fatura.
- **Orçamento**: verde abaixo de 70%, amarelo de 70% a 90%, vermelho acima de 90%. Conta despesas em conta e no cartão do mês, inclusive as pendentes.
- **Meta**: aporte mensal necessário = restante ÷ meses até o prazo, arredondado para cima. O resgate não pode deixar o saldo guardado negativo. Uma meta pode ser a **reserva de emergência** (no máximo uma ativa).
- **Tipo de gasto**: categorias de despesa são `FIXED`, `CUTTABLE` ou `VARIABLE` (subcategoria sem valor herda do pai). Fixo + Cortável formam as **Saídas**; Variável e despesas sem categoria formam o **Diário**. **Performance** = Entradas − (Saídas + Diário).
- **Faixas de saldo** (padrão, configuráveis): verde escuro ≥ R$ 2.000, verde claro ≥ R$ 1.000, amarelo ≥ R$ 0, vermelho claro ≥ −R$ 500, vermelho abaixo disso.

O contrato completo da v2 (modelos, insights, projeção, planilhas) está em [docs/product-v2-contract.md](docs/product-v2-contract.md); os recursos da v3 (tags, assinaturas, alertas, investimentos, dívidas, patrimônio, MCP via HTTP, rede local, assistente e calculadoras) em [docs/product-v3-contract.md](docs/product-v3-contract.md). As mudanças por versão estão no [CHANGELOG.md](CHANGELOG.md).

### API (resumo)

Além de contas, cartões, faturas, transações, categorias, orçamentos e metas em `/api/*`:

| Recurso | Rotas |
| --- | --- |
| Recorrências (compromissos) | `GET/POST /api/recurring`, `PATCH/DELETE /api/recurring/{id}`, `POST /api/recurring/{id}/post` |
| Configurações | `GET/PATCH /api/settings` (limite mensal, reserva, faixas de saldo, plano de gastos) |
| Automações | `GET/POST /api/rules`, `PATCH/DELETE /api/rules/{id}`, `POST /api/rules/apply` |
| Desejos | `GET/POST /api/wishlist`, `PATCH/DELETE /api/wishlist/{id}` |
| Insights | `GET /api/insights/overview`, `/projection?days=90`, `/year?year=2026`, `/commitments` |
| Planilhas | `GET /api/spreadsheet/export.xlsx?year=2026`, `GET /api/spreadsheet/template.xlsx`, `POST /api/import/preview`, `POST /api/import/commit` |
| Exportação do extrato | `GET /api/transactions/export?format=csv\|ofx\|xlsx` (mesmos filtros do extrato) |
| Tags | `GET/POST /api/tags`, `PATCH/DELETE /api/tags/{id}`, `GET /api/insights/tags` |
| Assinaturas e alertas | `GET /api/insights/subscriptions` (+ `/{key}/track`, `/{key}/dismiss`), `GET /api/alerts`, `POST /api/alerts/{id}/dismiss` |
| Fluxo de caixa e “posso comprar?” | `GET /api/insights/cashflow?months=3&basis=CASH\|ACCRUAL`, `POST /api/insights/can-afford` |
| Investimentos | `GET/POST /api/investments`, `PATCH/DELETE /api/investments/{id}`, `POST .../{id}/value\|contribution\|redeem`, `GET /api/investments/summary` |
| Dívidas | `GET/POST /api/loans`, `PATCH/DELETE /api/loans/{id}`, `POST /api/loans/{id}/pay`, `GET /api/loans/strategy?extraCents=0` |
| Patrimônio | `GET /api/insights/net-worth?months=12` |
| Assistente | `GET /api/ai/status`, `PUT /api/ai/key`, `POST /api/ai/chat` (SSE), `POST /api/ai/receipt` |
| MCP e sistema | `POST /api/mcp`, `GET /api/system/info` |
| Espaços | `GET/POST /api/spaces`, `PATCH /api/spaces/{slug}`, `DELETE /api/spaces/{slug}?confirm=<slug>`, `GET /api/spaces/overview` |
| Casa (divisão) | `GET/POST /api/members`, `PATCH/DELETE /api/members/{id}`, `GET /api/members/balances?month&year`, `POST /api/members/settle` |
| Empresa | `GET /api/business/metrics?month&year`, `GET /api/business/dre?year` |

**Espaços** ([docs/product-v3-spaces-contract.md](docs/product-v3-spaces-contract.md)): cada espaço é um SQLite separado em `<pasta do banco>/spaces/<slug>.db`, listado em `<pasta do banco>/spaces.json`; o banco atual é o espaço `pessoal`. O cabeçalho `X-Nummo-Space: <slug>` escolhe o espaço em qualquer rota `/api/*` (ausente = `pessoal`, inexistente = 404; em links com `?token=` vale `?space=<slug>`). Apagar um espaço move o arquivo para `spaces/trash/`. Com PostgreSQL (`DATABASE_URL`) há só o espaço `pessoal` e criar outro responde 501.

- **CSV**: separador `;`, vírgula decimal e BOM UTF-8, para abrir direto no Excel em português.
- **OFX 1.02**: aceito por planilhas e apps financeiros.
- **XLSX**: aba `Lançamentos` com filtro automático; a exportação anual inclui as abas do ano, Economia, Lançamentos e Categorias.

### CLI

A CLI acessa o banco local **diretamente** (sem precisar manter o servidor aberto). Para apontar para uma API remota, use `--api <url>` (ou `NUMMO_API_URL`) e `--token <token>` (ou `NUMMO_TOKEN` / `NUMMO_PASSWORD`).

```bash
nummo                    # sem argumentos: inicia o servidor e abre o navegador
nummo --help
nummo version
nummo serve [--port 3333] [--seed]
nummo seed
nummo saldo
nummo resumo --mes 10 --ano 2026
nummo extrato --busca mercado
nummo despesa 45,90 almoço --categoria alimentação
nummo receita 3200 freelance --conta nubank
nummo transferir 500 --de nubank --para xp
nummo compra 3500 notebook --cartao ultravioleta --parcelas 10
nummo cartoes
nummo faturas ultravioleta --pagar 11/2026 --conta nubank
nummo orcamentos
nummo metas
nummo guardar 200 --meta reserva
nummo exportar --formato ofx --saida extrato.ofx
nummo exportar --formato xlsx --ano 2026
nummo importar planilha.xlsx --conta nubank [--simular]
nummo projecao [--dias 30]
nummo fixas
nummo insights [--mes 11 --ano 2026]
nummo assinaturas                        # assinaturas detectadas no histórico
nummo alertas                            # alertas e dicas do momento
nummo posso 2400 celular --parcelas 10 --cartao ultravioleta   # cabe na projeção?
nummo perguntar "Onde estou gastando mais?"   # assistente no terminal (API do Claude, com a sua chave)
nummo investimentos                      # posições, rentabilidade e alocação
nummo dividas                            # dívidas e estratégia de quitação
nummo patrimonio                         # evolução do patrimônio mês a mês
nummo serve --lan                        # acesso pela rede local (exige NUMMO_PASSWORD)
nummo status
nummo espacos                            # espaços (pessoal, casa, empresa)
nummo espacos criar Casa --tipo casa     # novo espaço (casa, empresa ou pessoal)
nummo espacos visao                      # visão unificada de todos os espaços
nummo seed --espaco casa                 # demo da casa (cria o espaço "casa" se faltar); --espaco empresa idem
nummo --espaco casa divisao              # quem pagou, a parte de cada um e acertos sugeridos
nummo --espaco casa divisao acertar Ana Bruno 120,00 [--de-conta X --para-conta Y]
nummo --espaco empresa empresa           # MRR, ARR, churn, queima e runway
nummo --espaco empresa empresa dre       # DRE anual
```

A flag global `--espaco <slug>` (ou `NUMMO_SPACE`) vale para todos os comandos, inclusive `nummo mcp`.

Contas, cartões, categorias e metas aceitam nome parcial sem diferenciar maiúsculas.

### Autenticação

Por padrão, em uso local sem `NUMMO_PASSWORD`, a API roda em modo aberto e o `serve` escuta só em `127.0.0.1`. Para abrir na rede local, use `nummo serve --lan` (ou `NUMMO_LAN=1`), que exige senha:

1. Defina `NUMMO_PASSWORD` no `.env` com uma senha forte (e opcionalmente `NUMMO_AUTH_SECRET` e `NUMMO_API_TOKEN`, um token fixo para scripts, MCP via HTTP e a API pessoal).
2. Na interface web, uma tela de login passa a ser exigida automaticamente e armazena um token de sessão assinado (HMAC-SHA256, válido por 30 dias).
3. Na CLI e no MCP remotos, defina `NUMMO_TOKEN` (ou `NUMMO_PASSWORD`) ou passe `--token`.
4. O webhook do Telegram (`/api/telegram/webhook`) continua acessível mediante validação do cabeçalho `x-telegram-bot-api-secret-token`.

### Servidor MCP

O servidor MCP roda como subcomando do mesmo binário (`nummo mcp`) e funciona direto no SQLite local (ou apontando para `NUMMO_API_URL`). Use o caminho do binário instalado:

```json
{
  "mcpServers": {
    "nummo": {
      "command": "/caminho/para/nummo",
      "args": ["mcp"]
    }
  }
}
```

No Windows, algo como `"C:/Users/<você>/AppData/Local/Nummo/nummo.exe"` (destino do `install.ps1`); no macOS/Linux, `~/.local/bin/nummo` expandido para o caminho absoluto.

Tools de leitura: `get_summary`, `get_cashflow`, `get_category_spending`, `get_upcoming_bills`, `list_accounts`, `list_cards`, `list_card_invoices`, `list_transactions`, `list_categories`, `list_budgets`, `list_goals`, `get_insights`, `get_projection`, `get_year_overview`, `list_recurring`, `list_tags`, `get_subscriptions`, `get_alerts`, `can_afford`, `get_cashflow_basis`, `list_investments`, `get_investment_summary`, `list_loans`, `get_debt_strategy`, `get_net_worth_history`, `list_members`, `get_member_balances`, `get_business_metrics`, `get_business_dre`. Escrita: `create_expense`, `create_income`, `create_card_expense`, `transfer`, `pay_invoice`, `set_budget`, `contribute_goal`, `create_recurring`, `export_transactions`. Os valores são em centavos.

#### MCP via HTTP

Com o `serve` rodando, as mesmas tools ficam em `POST /api/mcp` (Streamable HTTP, JSON-RPC 2.0), protegido pelo mesmo Bearer da API. Use como token o `NUMMO_API_TOKEN` (recomendado) ou a `NUMMO_PASSWORD`; em modo aberto, sem senha, o cabeçalho é dispensado. No Claude Code:

```bash
claude mcp add --transport http nummo http://localhost:3333/api/mcp --header "Authorization: Bearer <token>"
```

Para outro espaço, acrescente `--header "X-Nummo-Space: <slug>"` (no stdio, `"args": ["mcp", "--espaco", "<slug>"]`). Outros clientes MCP com transporte HTTP usam a mesma URL e cabeçalho. **Configurações → API e MCP** mostra os trechos prontos (stdio e HTTP) e a URL da API. O mesmo token dá acesso à **API pessoal** (`/api/*`, resumo abaixo) para scripts e automações.

### Bot do Telegram

1. Crie o bot com o [@BotFather](https://t.me/BotFather) e coloque o token em `TELEGRAM_BOT_TOKEN`.
2. Defina `TELEGRAM_WEBHOOK_SECRET` com um valor aleatório.
3. Exponha a API com HTTPS e registre o webhook:
   ```bash
   curl "https://api.telegram.org/bot<TOKEN>/setWebhook?url=https://<host>/api/telegram/webhook&secret_token=<SECRET>"
   ```
4. Mande qualquer mensagem ao bot. Ele responde com o seu chat id; coloque esse valor em `TELEGRAM_CHAT_ID` e reinicie o servidor.

Comandos: `/saldo`, `/resumo`, `/extrato`, `/ajuda`. Para lançar uma despesa rápida, envie algo como `45,90 almoço #alimentacao`.

### Estrutura

```text
cmd/nummo/          entrypoint do binário único (modo duplo clique, version, serve, seed, mcp, CLI)
internal/
  config/             carregamento de .env e variáveis de ambiente
  domain/             contratos JSON, datas e fuso, centavos, faturas, orçamentos, metas, insights, CSV/OFX
  db/                 driver SQLite (padrão) e PostgreSQL (opcional) + migrations automáticas
  store/              repositórios SQL e seed idempotente
  service/            regras de negócio, insights, importação, auth HMAC, notificações e bot Telegram
  spreadsheet/        leitura e escrita de planilhas (xlsx, CSV, OFX), sem banco
  httpapi/            rotas /api/*, CORS, auth, recover, limite de corpo, timeouts e SPA embutida
  client/             backend unificado (local in-process ou HTTP remoto)
  cli/                comandos Cobra e renderização de tabelas/barras no terminal
  mcp/                servidor MCP JSON-RPC 2.0 (stdio e HTTP em /api/mcp)
  ai/                 assistente com a API do Claude (chave do usuário)
  webui/              embedding de apps/web/dist via go:embed
  testutil/           bancos isolados para testes (SQLite em memória + PostgreSQL opcional)
apps/web/             interface React 19 + Vite 8 + Tailwind v4 (e a landing em /inicio)
packages/contracts/   schemas Zod usados pelo frontend
scripts/              start (rodar do código), build, release (6 plataformas) e instaladores install.sh / install.ps1
Dockerfile            imagem multi-stage (Node → Go → Alpine); docker-compose.yaml com app e postgres (profiles opcionais)
.github/workflows/    CI (inclui build da imagem Docker) e release por tag (v*)
```

## Licença

[MIT](LICENSE) — use, modifique e redistribua à vontade, mantendo o aviso de copyright.
