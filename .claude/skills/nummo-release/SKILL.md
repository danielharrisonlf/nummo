---
name: nummo-release
description: Política de versionamento e roteiro de release do Nummo (antes FinFlow; binário Go com web embutida, CLI e MCP; app no navegador em /app/; imagem Docker; landing pública). Toda release sobe o PATCH (0.6.1 → 0.6.2 → 0.6.3…), como no PC Remote; MINOR ou MAJOR só a pedido explícito do usuário. Use antes de qualquer release, bump de versão, tag, publicação no GitHub ou deploy da landing, e quando alguém perguntar "que versão é essa?", "isso é major, minor ou patch?", "posso publicar?", "como lanço a próxima versão?". Também ao mexer no schema do banco, nas rotas da API, nas tools do MCP, nos comandos da CLI, nas variáveis de ambiente, no armazenamento do navegador ou nos nomes dos assets de release, porque isso exige um plano de compatibilidade.
---

# Versionamento e release do Nummo

Mesma política do PC Remote (skill `pc-remote-release`): **toda release sobe o PATCH**. Números no formato
**Semantic Versioning 2.0.0**, mensagens em **Conventional Commits** e notas no estilo **Keep a Changelog**, em
pt-BR. Fontes e o porquê de cada regra em [references/fundamentos.md](references/fundamentos.md).

## 1. Toda release é a próxima PATCH

Regra do usuário (08/12/2026): **0.6.1 → 0.6.2 → 0.6.3 → …**, sem saltos para 0.7.0 ou 0.8.0.

| Commits na release | Número | Exemplo |
|---|---|---|
| `feat:`, `fix:`, `perf:`, `revert:` | PATCH | `0.6.2 → 0.6.3` |
| `feat!:`, `fix!:` ou rodapé `BREAKING CHANGE:` | PATCH, **depois** de tornar a mudança compatível (§2) | `0.6.2 → 0.6.3` |
| Só `docs:`, `test:`, `refactor:`, `chore:`, `ci:`, `build:`, `style:` | não lança | — |

- **MINOR ou MAJOR só quando o usuário pedir explicitamente** ("lança como 0.7.0", "isso é a 1.0.0"). Não suba por
  conta própria, nem para uma mudança que o SemVer chamaria de incompatível.
- **Mudança incompatível vira compatível antes de sair**: migração automática de dados, nomes antigos aceitos como
  alias, variáveis e cabeçalhos legados lidos como fallback, assets antigos publicados lado a lado. Ela sai como
  PATCH com as notas explicando o que mudou e o que continua funcionando.
- Se não houver como manter a compatibilidade, **pare e pergunte ao usuário** antes de lançar: ele decide se aceita a
  quebra numa PATCH, se pede um MINOR ou se a mudança espera.

## 2. Checklist: o que precisa de plano de compatibilidade

A "API pública" do Nummo é tudo de que o usuário, um script ou outra peça já instalada depende. Mexer em qualquer
item abaixo exige um plano de compatibilidade (o que garante que a instalação existente continua funcionando)
descrito no PR e nas notas da release:

1. **Banco de dados** (`internal/db/schema.go`, `internal/store`): uma versão nova que não abre ou não migra sozinha
   um banco de versão anterior; migração que apaga ou reinterpreta dados; mudança de unidade (dinheiro sempre em
   centavos inteiros, datas `YYYY-MM-DD`); backup `.db` que deixa de abrir no desktop ou no navegador. Coluna ou
   tabela **nova e aditiva** (`ADD COLUMN`/`CREATE TABLE IF NOT EXISTS`, que a versão anterior ignora) já é compatível.
2. **API REST** (`/api/*`, `internal/httpapi`): remover ou renomear rota, campo, cabeçalho ou valor de enum; mudar
   semântica, unidade ou código de status; exigir campo antes opcional; mudar autenticação. Campo **novo** em resposta
   ou campo **opcional** novo em entrada já é compatível. A CLI remota (`--api`), o MCP via HTTP e scripts de terceiros
   dependem dela.
3. **MCP** (`internal/mcp`): remover ou renomear tool ou o servidor, tornar argumento obrigatório, mudar o formato do
   resultado.
4. **CLI** (`internal/cli`): remover ou renomear comando, flag ou o próprio binário, mudar o significado de uma flag ou
   o código de saída.
5. **Configuração e dados salvos**: variável de ambiente ou chave do `.env` removida ou renomeada (mantenha o nome
   antigo como fallback, como os `FINFLOW_*`); valor salvo em `settings` que a versão nova deixa de ler; mudança de
   padrão que quebra uma instalação existente (porta, bind, local do banco: migre os arquivos, como
   `finflow/finflow.db` → `nummo/nummo.db`).
6. **Armazenamento do navegador** (`apps/web/src/runtime/**`, `internal/db/browser.go`, chaves do `localStorage`):
   caminho dos arquivos no OPFS (`/finflow/*.db`), nome do Web Lock e dos canais, catálogo de espaços ou formato do
   backup `.zip` que a versão nova não reconhece.
7. **Contrato de distribuição** (ver §5): padrão da tag, nomes dos assets, `checksums.txt`, URLs usadas pela landing
   e pelos instaladores, serviços e volumes do `docker-compose.yaml`, endereço `/app/`.
8. **Remoção** de uma funcionalidade que o usuário usa.

Na dúvida se algo quebra, trate como se quebrasse e faça o plano.

## 3. Uma versão para todas as superfícies

O binário (desktop, CLI, MCP), o app no navegador (`nummo.wasm`, compilado do mesmo commit), a imagem Docker e a
landing que aponta para os downloads saem **juntos e com o mesmo número**. Não existe versão separada do app no
navegador: o `/app/` publicado é sempre o da última release estável.

## 4. Onde a versão mora

- `package.json` da raiz, `apps/web/package.json` e `packages/contracts/package.json`: campo `version` = `X.Y.Z`.
  O `scripts/build-wasm.mjs` lê a versão da raiz quando não recebe argumento.
- Binário: `-ldflags "-X main.version=vX.Y.Z"` (`scripts/release.mjs <tag>`; o workflow usa a tag). Builds locais
  sem tag mostram `dev`.
- `CHANGELOG.md` (entrada `## [X.Y.Z] — AAAA-MM-DD` e links no fim), `docs/releases/X.Y.Z.md` (notas da release no
  GitHub) e `docs/VERSIONS.md` (versões verificadas e compatibilidade).
- **Tag:** `vX.Y.Z`, no commit de merge na `main`. Versões de teste: `vX.Y.Z-rc.N`, publicadas como pré-release.

## 5. Contrato de distribuição (não quebre)

A landing, os instaladores e as instruções do README procuram as versões assim. Mudar qualquer item exige plano de
compatibilidade (§2.7).

| Quem procura | O que precisa existir |
|---|---|
| Landing e README (botão Baixar) | Release **Latest** (não pré-release, não rascunho) com `nummo-windows-amd64.zip`, `nummo-windows-arm64.zip`, `nummo-darwin-amd64.tar.gz`, `nummo-darwin-arm64.tar.gz`, `nummo-linux-amd64.tar.gz`, `nummo-linux-arm64.tar.gz` em `.../releases/latest/download/` |
| Links antigos (antes FinFlow) | as cópias `finflow-<os>-<arch>.zip`/`.tar.gz`, com os mesmos bytes dos `nummo-*` e listadas no `checksums.txt` (o `scripts/release.mjs` gera as duas) |
| `scripts/install.sh` / `install.ps1` | os assets `nummo-*` + `checksums.txt` no formato do `sha256sum` (`<hash>  <arquivo>`), lidos de `raw.githubusercontent.com/.../main/scripts/` |
| Docker | `docker compose up -d` com o serviço `app`, o volume `finflow_data` e o banco em `/data/finflow.db` (nomes legados mantidos: o banco do usuário mora neles) |
| App no navegador | `/app/` na landing pública; banco em `/finflow/*.db` no OPFS; backups `.db` e `.zip` (com `spaces.json`) restauráveis |
| Quem atualiza o binário à mão | o banco no lugar de sempre (`%AppData%\nummo\nummo.db`, `~/.config/nummo/`, `~/Library/Application Support/nummo/`), aberto e migrado sem ação manual; a pasta antiga `finflow/finflow.db` é migrada na primeira execução |

Versões em teste ficam invisíveis para quem segue `releases/latest`: tag `vX.Y.Z-rc.N`, que o workflow marca como
pré-release (tags com `-`).

## 6. Roteiro de release

1. **Descubra a versão:** `node .claude/skills/nummo-release/scripts/suggest-version.mjs --fetch` na raiz do repo.
   O script lista os commits desde a última tag por tipo, sugere a próxima PATCH e avisa quando há commits
   incompatíveis ou arquivos sensíveis do §2 mudaram. Revise o §2 manualmente nesses avisos: o script lê só as
   mensagens dos commits e os nomes dos arquivos.
2. **Explique ao usuário antes de aplicar**, no formato do §8. Se houver mudança incompatível, mostre o plano de
   compatibilidade e espere a confirmação.
3. **Commit de release** (branch `release/X.Y.Z` ou dentro do PR da funcionalidade): `chore(release): X.Y.Z` com os
   arquivos do §4 — versões dos três `package.json`, entrada no `CHANGELOG.md`, `docs/releases/X.Y.Z.md` e
   `docs/VERSIONS.md`.
4. **Testes:** `gofmt -l cmd internal` vazio, `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./cmd/nummo-wasm/
   ./internal/...`, `go test ./...` (e em PostgreSQL com `NUMMO_TEST_DATABASE_URL`), `go mod tidy -diff`,
   staticcheck, `pnpm lint`, `pnpm typecheck`, `pnpm test:e2e`, `pnpm build:browser` + `pnpm test:e2e:browser`,
   suítes da landing e `docker compose config -q`.
5. **PR → CI verde → merge na `main`** (sem force-push na `main`).
6. **Tag** `vX.Y.Z` no commit de merge e push da tag. O workflow `release.yml` gera os pacotes + `checksums.txt` e
   publica a release como **Latest** com as notas de `docs/releases/X.Y.Z.md`.
7. **Landing e app no navegador:** `pnpm build:browser`, `node apps/web/scripts/build-public-landing.mjs`,
   `vercel deploy --prebuilt --prod --yes --cwd apps/web/test-results/vercel-landing` (gere o pacote logo antes do
   deploy: o Playwright apaga `test-results/`).
8. **Confira pelo caminho público**, sem login:
   - `api.github.com/repos/danielharrisonlf/nummo/releases/latest` mostra a tag nova;
   - `.../releases/latest/download/checksums.txt` responde 200 e o `.zip` baixado tem o hash publicado (o
     `nummo-*` e o `finflow-*` legado);
   - o binário baixado responde `nummo version` com `vX.Y.Z` e sobe pelo duplo clique;
   - `node apps/web/scripts/verify-public-landing.mjs https://nummo-app.vercel.app/` passa (landing e `/app/`).

## 7. Nunca faça

- **Não suba MINOR ou MAJOR por conta própria.** A próxima versão é sempre a próxima PATCH, salvo pedido explícito
  do usuário.
- **Não baixe nem reaproveite números.** Uma versão publicada é imutável (SemVer, regra 3). Depois de `0.6.1` vem
  `0.6.2`, nunca `0.5.x` de novo.
- **Não apague, mova ou recrie uma tag publicada.** Errou? Lance a próxima PATCH com a correção.
- **Não troque o arquivo de uma versão já publicada** por bytes diferentes com o mesmo número (o `checksums.txt`
  publicado deixaria de bater).
- **Não publique como pré-release** uma versão que o botão Baixar precisa ver, nem como Latest uma versão em teste.
- **Não mude** nomes de asset, padrão de tag, formato do `checksums.txt`, serviços/volumes do Docker ou o caminho do
  banco sem o plano de compatibilidade do §2.
- **Não lance a 1.0.0 por conta própria**: só a pedido do usuário, e com os critérios do §9 atendidos.

## 8. Como apresentar a proposta ao usuário

```
Nummo: 0.6.2 → 0.6.3  (PATCH)
  • feat: <resumo>             → funcionalidade compatível
  • fix: <resumo>              → correção
  • feat!: <resumo>            → incompatível na origem; compatibilidade: <migração, alias ou fallback>
  Banco: migração aditiva automática; backups .db anteriores continuam abrindo.
  API/MCP/CLI: sem remoções (nomes antigos continuam aceitos).
  Atualização: baixar o novo executável (ou git pull + pnpm start, ou docker compose up -d --build); dados preservados.
```

Diga explicitamente o que mudou de nome ou de comportamento e o que continua funcionando do jeito antigo.

## 9. Quando ir para a 1.0.0

Só quando o usuário pedir. Antes de propor, confira os critérios:

- schema do banco declarado estável, com migrações testadas a partir de cada versão publicada;
- API REST, tools do MCP e comandos da CLI documentados como contrato estável;
- binários assinados (Authenticode no Windows, notarização no macOS);
- uso real por algum tempo com backup e restauração exercitados (desktop e navegador);
- atualização de uma versão para a seguinte validada nos três caminhos (executável, código-fonte e Docker).
