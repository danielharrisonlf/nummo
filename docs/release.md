# Como publicar uma release

Cada release publica seis pacotes com nomes fixos (sem versão no nome), as cópias com o nome legado e um `checksums.txt`:

```text
nummo-windows-amd64.zip    nummo-windows-arm64.zip
nummo-darwin-amd64.tar.gz  nummo-darwin-arm64.tar.gz
nummo-linux-amd64.tar.gz   nummo-linux-arm64.tar.gz
finflow-windows-amd64.zip  ...                         (mesmos bytes, nomes de antes do Nummo)
checksums.txt
```

As cópias `finflow-<os>-<arch>.*` (o Nummo antes se chamava FinFlow) têm exatamente os mesmos bytes dos `nummo-*` e também entram no `checksums.txt`: links antigos para `.../releases/latest/download/finflow-windows-amd64.zip` continuam baixando a versão atual. A landing, o README e os instaladores usam só os nomes novos.

Por isso `https://github.com/danielharrisonlf/nummo/releases/latest/download/<arquivo>` sempre aponta para a última release estável. A landing, o README e os scripts `scripts/install.sh` / `scripts/install.ps1` dependem desses nomes: não os altere sem atualizar os três.

Cada pacote contém o binário (`nummo` ou `nummo.exe`) e um `LEIA-ME.txt` com como abrir, onde ficam os dados, como parar e o aviso da troca de nome (FinFlow → Nummo, com a migração automática dos dados).

## Caminho recomendado: tag + workflow

A política de números e o roteiro completo estão na skill [`.claude/skills/nummo-release`](../.claude/skills/nummo-release/SKILL.md) (como no PC Remote, toda release sobe o PATCH: 0.6.1 → 0.6.2 → 0.6.3…; MINOR/MAJOR só a pedido explícito, e mudança incompatível sai como PATCH depois de ganhar um plano de compatibilidade). Resumo:

1. Descubra a versão: `node .claude/skills/nummo-release/scripts/suggest-version.mjs --fetch` e revise os arquivos sensíveis e os commits incompatíveis que ele apontar.
2. Commit `chore(release): X.Y.Z` com: `version` nos três `package.json` (raiz, `apps/web`, `packages/contracts`), a seção “Não lançado” do [`CHANGELOG.md`](../CHANGELOG.md) virando `## [X.Y.Z] — AAAA-MM-DD` (com os links no fim), as notas `docs/releases/X.Y.Z.md` e o [`docs/VERSIONS.md`](VERSIONS.md).
3. PR com CI verde → merge na `main`.
4. Tag no commit de merge:

   ```bash
   git tag -a vX.Y.Z -m "Nummo vX.Y.Z"
   git push origin vX.Y.Z
   ```

5. O workflow [`.github/workflows/release.yml`](../.github/workflows/release.yml) confere se a tag bate com os `package.json` e se existem as notas, roda `node scripts/release.mjs vX.Y.Z` e cria a GitHub Release como **Latest** com o texto de `docs/releases/X.Y.Z.md`. Se a release já existir, o workflow falha: versão publicada não é substituída — lance a próxima.

Tags com hífen (`v0.3.0-rc.1`) viram **pre-release** e não entram em `releases/latest`.

## Caminho manual: build local + gh

```bash
pnpm install
pnpm release v0.2.0                       # = node scripts/release.mjs v0.2.0
gh release create v0.2.0 dist/release/* --title "Nummo v0.2.0" --generate-notes
```

Sem versão explícita, o script usa `NUMMO_VERSION`, a tag do GitHub Actions ou `git describe --tags --always --dirty`. Com `--skip-web`, reaproveita o web já embutido em `internal/webui/dist` (útil para repetir só a compilação Go).

## O que o script faz

1. `pnpm build:web` uma vez (contratos, web e cópia para `internal/webui/dist`, embutido via `go:embed`).
2. Para cada plataforma: `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -ldflags "-s -w -X main.version=<v>"`. O SQLite é pure Go, então não há toolchain C.
3. Empacota em `.zip` (Windows) ou `.tar.gz` (permissão 0755 no binário), escritos em Node puro, sem `zip`/`tar` externos.
4. Grava `dist/release/checksums.txt` no formato do `sha256sum -c`.

`dist/` é ignorado pelo Git.

## Conferência rápida

```bash
cd dist/release && sha256sum -c checksums.txt
tar -tzf nummo-linux-amd64.tar.gz          # nummo, LEIA-ME.txt
cmp nummo-linux-amd64.tar.gz finflow-linux-amd64.tar.gz   # cópia legada: mesmos bytes
```

No Windows, extraia o `.zip`, rode `nummo.exe version` e dê dois cliques em `nummo.exe`: o servidor sobe e o navegador abre em http://localhost:3333.

Os instaladores aceitam `NUMMO_DOWNLOAD_URL` para testar contra uma pasta local servida por HTTP:

```bash
(cd dist/release && python -m http.server 8765) &
NUMMO_DOWNLOAD_URL=http://localhost:8765 NUMMO_INSTALL_DIR=/tmp/ff sh scripts/install.sh
```

## Site público (landing + app no navegador)

O site da Vercel (`nummo-app.vercel.app`) publica a landing em `/` e o Nummo no navegador em `/app/` ([docs/browser-runtime-contract.md](browser-runtime-contract.md) §5). Ele não depende das releases do GitHub: refaça e publique sempre que o app ou a landing mudarem.

```bash
pnpm install
pnpm build:browser                                   # wasm + app → apps/web/dist-browser
node apps/web/scripts/build-public-landing.mjs       # pacote em apps/web/test-results/vercel-landing
node apps/web/scripts/serve-public-package.mjs 4180  # serve o pacote com as mesmas rotas da Vercel
node apps/web/scripts/verify-public-landing.mjs http://localhost:4180/   # em outro terminal
```

`build-public-landing.mjs` exige o projeto Vercel vinculado em `../finflow-landing/.vercel/project.json` e o `dist-browser` completo (`index.html`, `sw.js`, `manifest.webmanifest` e `runtime/`). Ele monta `.vercel/output` (Build Output API v3):

- `static/` com a landing e `static/app/` com o app;
- `config.json` com fallback de SPA (`/app/*` → `/app/index.html`, exceto `assets/`, `runtime/`, `icons/` e `fonts/`), `/app` → `/app/` (308), `Content-Type: application/wasm`, cache imutável em `/assets/*` e `/app/assets/*`, `no-cache` no `index.html`, no `sw.js` e nas rotas do app, e revalidação em `/app/runtime/*`.

A verificação confere a landing (temas, larguras, acessibilidade, CTAs **Baixar grátis**, **Código no GitHub** e **Experimentar no navegador**, as abas Executável/Código-fonte/Docker da seção de download, FAQ) e o app: `/app/` carrega, o runtime sobe, os dados de exemplo são criados e nenhuma requisição sai do próprio site; também confere o fallback de SPA, o MIME do `.wasm` e o manifest com `start_url`/`scope` `/app/`. O Chromium é obrigatório; no WebKit o app é reportado como `runtime-unsupported` se o motor não tiver o OPFS que o runtime usa.

Para publicar, a partir do pacote gerado:

```bash
cd apps/web/test-results/vercel-landing
vercel deploy --prebuilt            # prévia; confira e rode a verificação contra a URL da prévia
vercel deploy --prebuilt --prod     # produção
node ../../scripts/verify-public-landing.mjs https://nummo-app.vercel.app/
```

Cada build do app gera um `sw.js` com versão nova; quem estiver com o app aberto vê **Nova versão disponível — Recarregar** e os dados (no navegador da pessoa) não são tocados.

## Código-fonte e Docker

Não há artefato extra a publicar para quem roda a partir do código: `pnpm start` ([scripts/start.mjs](../scripts/start.mjs)) compila o web e o binário na máquina da pessoa, e `docker compose up -d` constrói a imagem localmente a partir do [`Dockerfile`](../Dockerfile). Antes de marcar a tag, confira os dois caminhos:

```bash
# clone limpo, como quem chega pelo README (use uma porta e um banco descartáveis)
git clone https://github.com/danielharrisonlf/nummo /tmp/ff && cd /tmp/ff
pnpm install && NUMMO_NO_BROWSER=1 API_PORT=3411 NUMMO_DB_PATH=/tmp/ff.db pnpm start -- --seed
curl -s http://127.0.0.1:3411/api/system/info

# imagem e compose (o job `docker` do CI faz o mesmo build e um smoke test, sem push)
docker build --build-arg NUMMO_VERSION=v0.5.0 -t nummo:local .
NUMMO_PORT=3412 docker compose -p nummo-check up -d app && docker compose -p nummo-check ps
docker compose -p nummo-check down -v
docker compose --profile postgres --profile test config -q   # valida os profiles opcionais
```

A imagem não é publicada em registry; quem usa Docker constrói a partir do repositório. As tags das imagens base (`node`, `golang`, `alpine`, `postgres`) ficam fixas no `Dockerfile` e no `docker-compose.yaml`: atualize-as de propósito, junto com o `go.mod` e o `engines` do `package.json`.

## Avisos para quem baixa

- Os binários não são assinados. O Windows SmartScreen pede **Mais informações → Executar assim mesmo**; no macOS, `xattr -d com.apple.quarantine nummo` libera o binário (o `install.sh` já faz isso).
- O repositório precisa ser público para que os links `releases/latest/download` e `raw.githubusercontent.com` funcionem sem autenticação.
