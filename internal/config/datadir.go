package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Pasta de dados padrão: <diretório de configuração do usuário>/nummo, com o banco pessoal nummo.db,
// os espaços (spaces.json e spaces/) e o log do modo duplo clique. Até a 0.6.1 o programa se chamava
// FinFlow e usava <diretório de configuração>/finflow/finflow.db; sem caminho explícito do banco, a
// primeira execução da versão nova migra a pasta e o arquivo (DefaultDBPath).
const (
	DataDirName = "nummo"
	DBFileName  = "nummo.db"

	legacyDataDirName = "finflow"    // nome legado da pasta (antes FinFlow)
	legacyDBFileName  = "finflow.db" // nome legado do banco (antes FinFlow)
)

// Trocáveis nos testes: diretório de configuração do usuário, renomeação e avisos (stderr; o stdout
// do `nummo mcp` é o protocolo).
var (
	userConfigDir = os.UserConfigDir
	rename        = os.Rename
	notify        = func(msg string) { fmt.Fprintln(os.Stderr, msg) }
)

// DefaultDBPath devolve o banco padrão (<UserConfigDir>/nummo/nummo.db), migrando antes os dados da
// versão anterior: se a pasta nummo não existe e a legada finflow existe, renomeia a pasta; depois,
// se nummo.db não existe, renomeia finflow.db (com -wal e -shm). Se algum passo falhar (no Windows,
// um FinFlow ainda aberto trava os arquivos), usa o local antigo nesta execução e avisa; nunca apaga
// nada. Devolve "" quando não há diretório de configuração.
func DefaultDBPath() string {
	return defaultDBPath(true)
}

// DataDir devolve a pasta onde ficam o banco padrão e o log do modo duplo clique, sem migrar nada:
// a nova se existir; senão a legada, se existir (migração ainda não feita ou impossível); senão a
// nova. "" quando não há diretório de configuração.
func DataDir() string {
	p := defaultDBPath(false)
	if p == "" {
		return ""
	}
	return filepath.Dir(p)
}

func defaultDBPath(migrate bool) string {
	base, err := userConfigDir()
	if err != nil || base == "" {
		return ""
	}
	dir := filepath.Join(base, DataDirName)
	legacyDir := filepath.Join(base, legacyDataDirName)
	if !exists(dir) && isDir(legacyDir) {
		if !migrate {
			return filepath.Join(legacyDir, legacyDBFileName)
		}
		if err := rename(legacyDir, dir); err != nil {
			notify(fmt.Sprintf("Nummo: não foi possível mover os dados de %s para %s (%v). Usando a pasta antiga "+
				"nesta execução; feche o FinFlow, se estiver aberto, e abra o Nummo de novo para concluir.", legacyDir, dir, err))
			return filepath.Join(legacyDir, legacyDBFileName)
		}
		notify(fmt.Sprintf("Nummo: dados movidos de %s para %s (antes FinFlow).", legacyDir, dir))
	}
	return migrateDBFile(dir, migrate)
}

// migrateDBFile renomeia <dir>/finflow.db para nummo.db quando só o nome antigo existe. Os arquivos
// -wal e -shm vão antes do principal (um banco sem o próprio WAL perderia as últimas gravações) e,
// se algum passo falhar, os já movidos voltam ao nome antigo.
func migrateDBFile(dir string, migrate bool) string {
	path := filepath.Join(dir, DBFileName)
	legacy := filepath.Join(dir, legacyDBFileName)
	if exists(path) || !exists(legacy) {
		return path
	}
	if !migrate {
		return legacy
	}
	if exists(path+"-wal") || exists(path+"-shm") {
		notify(fmt.Sprintf("Nummo: %s-wal ou -shm já existe sem %s; usando %s sem renomear.", path, DBFileName, legacy))
		return legacy
	}
	var moved []string
	for _, suffix := range []string{"-wal", "-shm", ""} {
		if suffix != "" && !exists(legacy+suffix) {
			continue
		}
		if err := rename(legacy+suffix, path+suffix); err != nil {
			for i := len(moved) - 1; i >= 0; i-- {
				_ = rename(path+moved[i], legacy+moved[i])
			}
			notify(fmt.Sprintf("Nummo: não foi possível renomear %s para %s (%v). Usando o arquivo antigo "+
				"nesta execução; feche o FinFlow, se estiver aberto, e abra o Nummo de novo para concluir.", legacy, DBFileName, err))
			return legacy
		}
		moved = append(moved, suffix)
	}
	notify(fmt.Sprintf("Nummo: banco renomeado de %s para %s em %s (antes FinFlow).", legacyDBFileName, DBFileName, dir))
	return path
}

// cwdDBFile é o banco relativo ao diretório atual quando não há diretório de configuração: nummo.db,
// ou o legado finflow.db se só ele existir ali.
func cwdDBFile() string {
	if !exists(DBFileName) && exists(legacyDBFileName) {
		return legacyDBFileName
	}
	return DBFileName
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil || !errors.Is(err, fs.ErrNotExist)
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
