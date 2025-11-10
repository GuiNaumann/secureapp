package storage

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type Store struct {
	base string // TODO: diretório onde os arquivos serão armazenados
}

type Meta struct {
	Original string // TODO: nome original enviado pelo usuário
	Storage  string // TODO: nome seguro gerado internamente
	Mime     string // TODO: tipo do arquivo (ex: image/png)
}

func New(base string) *Store {
	return &Store{base: base}
}

func (s *Store) Save(f multipart.File, hdr *multipart.FileHeader) (string, *Meta, error) {
	// TODO: captura extensão do arquivo p/ garantir preservação do tipo
	ext := filepath.Ext(hdr.Filename)
	if ext == "" {
		return "", nil, errors.New("invalid_ext")
	}

	// TODO: gera nome seguro único (protege contra path traversal e sobrescrita)
	name := uuid.New().String() + strings.ToLower(ext)

	// TODO: caminho final absoluto dentro do diretório configurado
	dst := filepath.Join(s.base, name)

	// TODO: cria o arquivo no storage
	out, err := os.Create(dst)
	if err != nil {
		return "", nil, err
	}
	defer out.Close()

	// TODO: copia o conteúdo enviado para o arquivo local
	_, err = io.Copy(out, f)
	if err != nil {
		return "", nil, err
	}

	// TODO: identifica o tipo MIME baseado na extensão
	m := mime.TypeByExtension(ext)

	// TODO: retorna metadados para salvar no banco
	return dst, &Meta{Original: hdr.Filename, Storage: name, Mime: m}, nil
}

func (s *Store) OpenSafe(storageName string) (io.ReadCloser, int64, string, string, error) {
	// TODO: bloqueia tentativa de Path Traversal (`../../etc/passwd`)
	if strings.Contains(storageName, "/") || strings.Contains(storageName, `\`) || strings.Contains(storageName, "..") {
		return nil, 0, "", "", errors.New("invalid_name")
	}

	// TODO: monta caminho seguro absoluto
	full := filepath.Join(s.base, storageName)
	abs, err := filepath.Abs(full)
	if err != nil {
		return nil, 0, "", "", err
	}

	// TODO: compara caminho para garantir que está dentro do `storage` e não escapou
	baseAbs, err := filepath.Abs(s.base)
	if err != nil {
		return nil, 0, "", "", err
	}

	rel, err := filepath.Rel(baseAbs, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return nil, 0, "", "", errors.New("forbidden")
	}

	// TODO: pega informações do arquivo (tamanho)
	fi, err := os.Stat(abs)
	if err != nil {
		return nil, 0, "", "", err
	}

	// TODO: abre para leitura segura
	r, err := os.Open(abs)
	if err != nil {
		return nil, 0, "", "", err
	}

	// TODO: detecta tipo MIME e monta header de download
	m := mime.TypeByExtension(filepath.Ext(storageName))
	disp := "attachment; filename=\"" + storageName + "\""

	return r, fi.Size(), m, disp, nil
}

func (s *Store) Delete(storageName string) error {
	// TODO: exclui arquivo físico
	full := filepath.Join(s.base, storageName)
	return os.Remove(full)
}
