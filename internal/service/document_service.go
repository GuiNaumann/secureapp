package service

import (
	"context"
	"io"
	"mime/multipart"

	"secureapp/internal/domain"
	"secureapp/internal/repository"
	"secureapp/internal/storage"
)

type DocumentService struct {
	repo  *repository.DocumentRepo // TODO: acesso ao banco (CRUD de documentos)
	store *storage.Store           // TODO: acesso ao armazenamento de arquivos
}

func NewDocumentService(r *repository.DocumentRepo, s *storage.Store) *DocumentService {
	return &DocumentService{repo: r, store: s}
}

func (s *DocumentService) Create(ctx context.Context, owner int64, title, body string, file multipart.File, hdr *multipart.FileHeader) (*domain.Document, error) {
	// TODO: variáveis para arquivo (caso exista upload)
	var filename, storageName, mime *string

	// TODO: processa upload do arquivo se foi enviado
	if file != nil && hdr != nil {
		path, meta, err := s.store.Save(file, hdr) // salva usando nome interno seguro
		if err != nil {
			return nil, err
		}
		filename = &meta.Original   // nome original do usuário
		storageName = &meta.Storage // nome interno seguro no servidor
		mime = &meta.Mime           // tipo MIME detectado
		_ = path                    // caminho físico (não é retornado)
	}

	// TODO: monta objeto documento para salvar no banco
	d := &domain.Document{
		OwnerID:     owner,
		Title:       title,
		Body:        body,
		Filename:    filename,
		StorageName: storageName,
		MimeType:    mime,
	}

	// TODO: persiste no banco
	err := s.repo.Create(ctx, d)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func (s *DocumentService) List(ctx context.Context, owner int64) ([]domain.Document, error) {
	// TODO: retorna somente documentos do usuário autenticado
	return s.repo.ListByOwner(ctx, owner)
}

func (s *DocumentService) Get(ctx context.Context, owner int64, id int64) (*domain.Document, error) {
	// TODO: busca documento pelo ID
	d, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// TODO: valida acesso (só dono ou documento público)
	if d.OwnerID != owner && !d.IsPublic {
		return nil, ErrUnauthorized
	}

	return d, nil
}

func (s *DocumentService) Update(ctx context.Context, owner, id int64, title, body string, file multipart.File, hdr *multipart.FileHeader) (*domain.Document, error) {
	// TODO: carrega documento para validar dono
	d, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.OwnerID != owner {
		return nil, ErrUnauthorized
	}

	// TODO: se enviou novo arquivo, substitui
	if file != nil && hdr != nil {
		path, meta, err := s.store.Save(file, hdr)
		if err != nil {
			return nil, err
		}
		d.Filename = &meta.Original
		d.StorageName = &meta.Storage
		d.MimeType = &meta.Mime
		_ = path
	}

	// TODO: atualiza campos do documento
	d.Title = title
	d.Body = body

	// TODO: salva alterações no banco
	err = s.repo.Update(ctx, d)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func (s *DocumentService) Delete(ctx context.Context, owner, id int64) error {
	// TODO: busca documento para validar dono e remover arquivo
	d, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if d.OwnerID != owner {
		return ErrUnauthorized
	}

	// TODO: remove arquivo físico se existir
	if d.StorageName != nil {
		_ = s.store.Delete(*d.StorageName)
	}

	// TODO: remove registro no banco
	return s.repo.Delete(ctx, id, owner)
}

type Download struct {
	Reader io.ReadCloser // TODO: stream de leitura do arquivo
	Size   int64         // TODO: tamanho do arquivo
}

func (s *DocumentService) Download(ctx context.Context, owner int64, storageName string) (*Download, string, string, error) {
	// TODO: abre arquivo de forma segura (protegendo contra path traversal)
	f, size, mime, disp, err := s.store.OpenSafe(storageName)
	if err != nil {
		return nil, "", "", err
	}

	// TODO: retorna arquivo + cabeçalhos
	return &Download{Reader: f, Size: size}, disp, mime, nil
}
