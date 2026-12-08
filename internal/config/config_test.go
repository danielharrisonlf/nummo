package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// resetDotEnv limpa o estado global do último .env carregado.
func resetDotEnv(t *testing.T) {
	t.Helper()
	dotEnv.dir, dotEnv.keys = "", nil
	t.Cleanup(func() { dotEnv.dir, dotEnv.keys = "", nil })
}

// unsetEnv remove a variável durante o teste e a restaura no fim.
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	_ = os.Unsetenv(key)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadFileParsing(t *testing.T) {
	resetDotEnv(t)
	for _, k := range []string{"FF_T_PLAIN", "FF_T_DQ", "FF_T_SQ", "FF_T_SPACES", "FF_T_EQ", "FF_T_EMPTY", "FF_T_COMMENTED"} {
		unsetEnv(t, k)
	}
	t.Setenv("FF_T_EXISTING", "do-ambiente")

	path := filepath.Join(t.TempDir(), ".env")
	writeFile(t, path, `# comentário
FF_T_PLAIN=valor
FF_T_DQ="com aspas duplas"
FF_T_SQ='com aspas simples'
  FF_T_SPACES  =  espaçado
FF_T_EQ=a=b
FF_T_EMPTY=
# FF_T_COMMENTED=nao
linha sem igual
FF_T_EXISTING=do-arquivo
`)
	if !loadFile(path) {
		t.Fatal("loadFile retornou false para arquivo existente")
	}

	want := map[string]string{
		"FF_T_PLAIN":    "valor",
		"FF_T_DQ":       "com aspas duplas",
		"FF_T_SQ":       "com aspas simples",
		"FF_T_SPACES":   "espaçado",
		"FF_T_EQ":       "a=b",
		"FF_T_EMPTY":    "",
		"FF_T_EXISTING": "do-ambiente",
	}
	for k, v := range want {
		if got, ok := os.LookupEnv(k); !ok || got != v {
			t.Errorf("%s = %q (definida=%v), want %q", k, got, ok, v)
		}
	}
	if _, ok := os.LookupEnv("FF_T_COMMENTED"); ok {
		t.Error("linha comentada não deveria definir FF_T_COMMENTED")
	}
	if dotEnv.keys["FF_T_EXISTING"] {
		t.Error("variável já existente no ambiente não deveria ser marcada como vinda do .env")
	}
	if !dotEnv.keys["FF_T_PLAIN"] {
		t.Error("FF_T_PLAIN deveria ser marcada como vinda do .env")
	}
	if loadFile(filepath.Join(t.TempDir(), "nao-existe.env")) {
		t.Error("loadFile deveria retornar false para arquivo inexistente")
	}
}

func TestDBPathResolution(t *testing.T) {
	cfgHome := t.TempDir()
	// os.UserConfigDir: APPDATA (Windows), XDG_CONFIG_HOME (Linux), HOME (macOS).
	t.Setenv("APPDATA", cfgHome)
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("HOME", cfgHome)
	userCfg, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	absPath := filepath.Join(t.TempDir(), "abs.db")
	unsetEnv(t, "FINFLOW_DB_PATH")

	t.Run("vazio usa diretório de configuração do usuário", func(t *testing.T) {
		resetDotEnv(t)
		unsetEnv(t, "NUMMO_DB_PATH")
		got := Load().DBPath
		want := filepath.Join(userCfg, "nummo", "nummo.db")
		if got != want {
			t.Fatalf("DBPath = %q, want %q", got, want)
		}
	})

	t.Run("absoluto é usado como está", func(t *testing.T) {
		resetDotEnv(t)
		t.Setenv("NUMMO_DB_PATH", absPath)
		if got := Load().DBPath; got != absPath {
			t.Fatalf("DBPath = %q, want %q", got, absPath)
		}
	})

	t.Run("relativo do ambiente é relativo ao diretório atual", func(t *testing.T) {
		resetDotEnv(t)
		t.Setenv("NUMMO_DB_PATH", filepath.Join("dados", "x.db"))
		want := filepath.Join(cwd, "dados", "x.db")
		if got := Load().DBPath; got != want {
			t.Fatalf("DBPath = %q, want %q", got, want)
		}
	})

	t.Run("relativo do .env é relativo ao diretório do .env", func(t *testing.T) {
		resetDotEnv(t)
		unsetEnv(t, "NUMMO_DB_PATH")
		envDir := t.TempDir()
		writeFile(t, filepath.Join(envDir, ".env"), "NUMMO_DB_PATH=dados/nummo.db\n")
		if !loadFile(filepath.Join(envDir, ".env")) {
			t.Fatal("loadFile falhou")
		}
		want := filepath.Join(envDir, "dados", "nummo.db")
		if got := Load().DBPath; got != want {
			t.Fatalf("DBPath = %q, want %q", got, want)
		}
	})

	t.Run("DATABASE_URL sqlite relativo do .env é relativo ao diretório do .env", func(t *testing.T) {
		resetDotEnv(t)
		unsetEnv(t, "DATABASE_URL")
		envDir := t.TempDir()
		writeFile(t, filepath.Join(envDir, ".env"), "DATABASE_URL=sqlite://dados/f.db\n")
		if !loadFile(filepath.Join(envDir, ".env")) {
			t.Fatal("loadFile falhou")
		}
		want := "sqlite://" + filepath.Join(envDir, "dados", "f.db")
		if got := Load().DatabaseURL; got != want {
			t.Fatalf("DatabaseURL = %q, want %q", got, want)
		}
	})

	t.Run("DATABASE_URL postgres do .env fica intacta", func(t *testing.T) {
		resetDotEnv(t)
		unsetEnv(t, "DATABASE_URL")
		envDir := t.TempDir()
		pg := "postgresql://u:p@localhost:5432/db?schema=public"
		writeFile(t, filepath.Join(envDir, ".env"), "DATABASE_URL="+pg+"\n")
		if !loadFile(filepath.Join(envDir, ".env")) {
			t.Fatal("loadFile falhou")
		}
		if got := Load().DatabaseURL; got != pg {
			t.Fatalf("DatabaseURL = %q, want %q", got, pg)
		}
	})

	t.Run("relativo do ambiente prevalece sobre o .env", func(t *testing.T) {
		resetDotEnv(t)
		t.Setenv("NUMMO_DB_PATH", "ambiente.db")
		envDir := t.TempDir()
		writeFile(t, filepath.Join(envDir, ".env"), "NUMMO_DB_PATH=arquivo.db\n")
		loadFile(filepath.Join(envDir, ".env"))
		want := filepath.Join(cwd, "ambiente.db")
		if got := Load().DBPath; got != want {
			t.Fatalf("DBPath = %q, want %q", got, want)
		}
	})

	t.Run("memória não é alterada", func(t *testing.T) {
		resetDotEnv(t)
		t.Setenv("NUMMO_DB_PATH", ":memory:")
		if got := Load().DBPath; got != ":memory:" {
			t.Fatalf("DBPath = %q, want :memory:", got)
		}
	})

	t.Run("DATABASE_URL continua sendo repassada", func(t *testing.T) {
		resetDotEnv(t)
		t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/nummo")
		if got := Load().DatabaseURL; got != "postgres://u:p@localhost:5432/nummo" {
			t.Fatalf("DatabaseURL = %q", got)
		}
	})
}

func TestGetenvFallsBackToLegacyName(t *testing.T) {
	cases := []struct {
		name, current, legacy, want, wantKey string
	}{
		{"só a nova", "novo", "", "novo", "NUMMO_FF_T_X"},
		{"só a legada (antes FinFlow)", "", "antigo", "antigo", "FINFLOW_FF_T_X"},
		{"as duas: a nova vence", "novo", "antigo", "novo", "NUMMO_FF_T_X"},
		{"nova só com espaços cai na legada", "   ", " antigo ", "antigo", "FINFLOW_FF_T_X"},
		{"nenhuma", "", "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range map[string]string{"NUMMO_FF_T_X": tc.current, "FINFLOW_FF_T_X": tc.legacy} {
				if v == "" {
					unsetEnv(t, k)
				} else {
					t.Setenv(k, v)
				}
			}
			if got := Getenv("FF_T_X"); got != tc.want {
				t.Fatalf("Getenv = %q, want %q", got, tc.want)
			}
			if _, key := lookup("FF_T_X"); key != tc.wantKey {
				t.Fatalf("lookup key = %q, want %q", key, tc.wantKey)
			}
		})
	}
}

func TestLoadReadsLegacyVariables(t *testing.T) {
	resetDotEnv(t)
	for _, k := range []string{"NUMMO_DB_PATH", "NUMMO_PASSWORD", "NUMMO_AUTH_SECRET", "NUMMO_API_TOKEN", "NUMMO_WEB_DIR", "DATABASE_URL"} {
		unsetEnv(t, k)
	}
	absPath := filepath.Join(t.TempDir(), "legado.db")
	t.Setenv("FINFLOW_DB_PATH", absPath)
	t.Setenv("FINFLOW_PASSWORD", "senha-antiga")
	t.Setenv("FINFLOW_AUTH_SECRET", "segredo-antigo")
	t.Setenv("FINFLOW_API_TOKEN", "token-antigo")
	t.Setenv("FINFLOW_WEB_DIR", "web-antiga")
	cfg := Load()
	if cfg.DBPath != absPath || cfg.Password != "senha-antiga" || cfg.AuthSecret != "segredo-antigo" ||
		cfg.APIToken != "token-antigo" || cfg.WebDir != "web-antiga" {
		t.Fatalf("Load com variáveis legadas = %+v", cfg)
	}

	// FINFLOW_DB_PATH relativo vindo do .env é relativo à pasta do .env, como o NUMMO_DB_PATH.
	unsetEnv(t, "FINFLOW_DB_PATH")
	envDir := t.TempDir()
	writeFile(t, filepath.Join(envDir, ".env"), "FINFLOW_DB_PATH=finflow.db\n")
	if !loadFile(filepath.Join(envDir, ".env")) {
		t.Fatal("loadFile falhou")
	}
	if got, want := Load().DBPath, filepath.Join(envDir, "finflow.db"); got != want {
		t.Fatalf("DBPath = %q, want %q", got, want)
	}
}

// fakeConfigDir aponta userConfigDir para uma pasta temporária e captura os avisos.
func fakeConfigDir(t *testing.T) (base string, notes *[]string) {
	t.Helper()
	base = t.TempDir()
	var got []string
	origDir, origNotify, origRename := userConfigDir, notify, rename
	userConfigDir = func() (string, error) { return base, nil }
	notify = func(msg string) { got = append(got, msg) }
	t.Cleanup(func() { userConfigDir, notify, rename = origDir, origNotify, origRename })
	return base, &got
}

func TestDefaultDBPathMigratesLegacyDataDir(t *testing.T) {
	errLocked := errors.New("arquivo em uso")
	cases := []struct {
		name string
		// files são criados (relativos à pasta de configuração falsa) com o próprio nome como conteúdo.
		files []string
		// failRename faz a renomeação falhar quando o destino termina com este sufixo.
		failRename string
		want       string
		// wantFiles devem existir no fim, com o conteúdo original (nome do arquivo de origem).
		wantFiles map[string]string
		gone      []string
		notes     int
	}{
		{
			name: "instalação nova",
			want: "nummo/nummo.db",
		},
		{
			name:  "pasta e banco antigos com -wal e -shm são movidos",
			files: []string{"finflow/finflow.db", "finflow/finflow.db-wal", "finflow/finflow.db-shm", "finflow/spaces.json", "finflow/spaces/casa.db"},
			want:  "nummo/nummo.db",
			wantFiles: map[string]string{
				"nummo/nummo.db": "finflow/finflow.db", "nummo/nummo.db-wal": "finflow/finflow.db-wal",
				"nummo/nummo.db-shm": "finflow/finflow.db-shm", "nummo/spaces.json": "finflow/spaces.json",
				"nummo/spaces/casa.db": "finflow/spaces/casa.db",
			},
			gone:  []string{"finflow", "nummo/finflow.db"},
			notes: 2,
		},
		{
			name:      "pasta nova já existe: a antiga fica intacta",
			files:     []string{"nummo/nummo.db", "finflow/finflow.db"},
			want:      "nummo/nummo.db",
			wantFiles: map[string]string{"nummo/nummo.db": "nummo/nummo.db", "finflow/finflow.db": "finflow/finflow.db"},
		},
		{
			name:      "pasta movida antes, banco ainda com o nome antigo",
			files:     []string{"nummo/finflow.db"},
			want:      "nummo/nummo.db",
			wantFiles: map[string]string{"nummo/nummo.db": "nummo/finflow.db"},
			notes:     1,
		},
		{
			name:      "nummo.db existente não é sobrescrito",
			files:     []string{"nummo/nummo.db", "nummo/finflow.db"},
			want:      "nummo/nummo.db",
			wantFiles: map[string]string{"nummo/nummo.db": "nummo/nummo.db", "nummo/finflow.db": "nummo/finflow.db"},
		},
		{
			name:       "pasta travada (FinFlow aberto no Windows): usa a antiga",
			files:      []string{"finflow/finflow.db"},
			failRename: string(filepath.Separator) + "nummo",
			want:       "finflow/finflow.db",
			wantFiles:  map[string]string{"finflow/finflow.db": "finflow/finflow.db"},
			gone:       []string{"nummo"},
			notes:      1,
		},
		{
			name:       "banco travado: desfaz o -wal já movido e usa o arquivo antigo",
			files:      []string{"finflow/finflow.db", "finflow/finflow.db-wal"},
			failRename: "nummo.db",
			want:       "nummo/finflow.db",
			wantFiles:  map[string]string{"nummo/finflow.db": "finflow/finflow.db", "nummo/finflow.db-wal": "finflow/finflow.db-wal"},
			gone:       []string{"nummo/nummo.db", "nummo/nummo.db-wal"},
			notes:      2,
		},
		{
			name:      "-wal novo órfão: não renomeia",
			files:     []string{"nummo/finflow.db", "nummo/nummo.db-wal"},
			want:      "nummo/finflow.db",
			wantFiles: map[string]string{"nummo/finflow.db": "nummo/finflow.db", "nummo/nummo.db-wal": "nummo/nummo.db-wal"},
			notes:     1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base, notes := fakeConfigDir(t)
			for _, f := range tc.files {
				p := filepath.Join(base, filepath.FromSlash(f))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				writeFile(t, p, f)
			}
			if tc.failRename != "" {
				rename = func(from, to string) error {
					if strings.HasSuffix(to, tc.failRename) {
						return errLocked
					}
					return os.Rename(from, to)
				}
			}
			if got, want := DefaultDBPath(), filepath.Join(base, filepath.FromSlash(tc.want)); got != want {
				t.Fatalf("DefaultDBPath = %q, want %q", got, want)
			}
			for f, content := range tc.wantFiles {
				data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(f)))
				if err != nil || string(data) != content {
					t.Errorf("%s = %q (%v), want conteúdo de %s", f, data, err, content)
				}
			}
			for _, f := range tc.gone {
				if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(f))); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("%s deveria não existir (err=%v)", f, err)
				}
			}
			if len(*notes) != tc.notes {
				t.Errorf("avisos = %d %q, want %d", len(*notes), *notes, tc.notes)
			}
			// Uma segunda execução não migra nada de novo nem repete avisos.
			before := len(*notes)
			DefaultDBPath()
			if tc.failRename == "" && len(*notes) != before && !strings.Contains(tc.name, "órfão") {
				t.Errorf("segunda execução avisou de novo: %q", (*notes)[before:])
			}
		})
	}
}

func TestDataDirAndLoadDoNotMigrateWithExplicitDatabase(t *testing.T) {
	resetDotEnv(t)
	base, notes := fakeConfigDir(t)
	writeFile(t, filepath.Join(base, "finflow.db"), "") // arquivo solto não é a pasta legada
	legacy := filepath.Join(base, "finflow")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(legacy, "finflow.db"), "dados")

	if got := DataDir(); got != legacy {
		t.Fatalf("DataDir = %q, want a pasta legada %q", got, legacy)
	}
	explicit := filepath.Join(t.TempDir(), "x.db")
	t.Setenv("NUMMO_DB_PATH", explicit)
	unsetEnv(t, "DATABASE_URL")
	if got := Load().DBPath; got != explicit {
		t.Fatalf("DBPath = %q, want %q", got, explicit)
	}
	unsetEnv(t, "NUMMO_DB_PATH")
	unsetEnv(t, "FINFLOW_DB_PATH")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/nummo")
	Load()
	if !isDir(legacy) || len(*notes) != 0 {
		t.Fatalf("com caminho explícito a pasta legada não pode ser migrada (notas: %q)", *notes)
	}

	// Sem nada explícito, Load migra e DataDir passa a ser a pasta nova.
	unsetEnv(t, "DATABASE_URL")
	if got, want := Load().DBPath, filepath.Join(base, "nummo", "nummo.db"); got != want {
		t.Fatalf("DBPath = %q, want %q", got, want)
	}
	if got, want := DataDir(), filepath.Join(base, "nummo"); got != want {
		t.Fatalf("DataDir = %q, want %q", got, want)
	}
}
