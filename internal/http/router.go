package http

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"secureapp/internal/config"
	"secureapp/internal/http/middleware"
	"secureapp/internal/security"
	"secureapp/internal/service"
)

// TODO: NewRouterWithBrute monta todas as rotas, middlewares e proteção anti-brute force
func NewRouterWithBrute(_ *config.Config, authSvc *service.AuthService, docSvc *service.DocumentService, brute *security.BruteStore) *gin.Engine {
	r := gin.New()

	// TODO: Loga cada requisição (endpoint, método, IP)
	r.Use(middleware.RequestLog())

	// TODO: Garante que o servidor não cai se ocorrer panic
	r.Use(gin.Recovery())

	// TODO: Permite acesso via browser sem bloqueio (CORS básico)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // front
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// TODO: Cria handlers de login e documento
	ah := NewAuthHandler(authSvc, brute)
	dh := NewDocumentHandler(docSvc)

	// TODO: Rota pública (não precisa token)
	r.POST("/login", ah.Login)

	// TODO: Área protegida (exige JWT válido)
	auth := r.Group("/")
	auth.Use(middleware.JWT(authSvc))

	auth.POST("/documents", dh.Create)
	auth.GET("/documents", dh.List)
	auth.GET("/documents/:id", dh.Get)
	auth.PUT("/documents/:id", dh.Update)
	auth.DELETE("/documents/:id", dh.Delete)
	auth.GET("/download/:storage_name", dh.Download)

	return r
}

//TODO:
//TODO: =====================================================================================================================
//TODO: AUTH HANDLER (LOGIN + BRUTE FORCE + LOGS)
//TODO: =====================================================================================================================
//TODO:

// TODO: AuthHandler recebe serviço de autenticação e controle anti-brute-force
type AuthHandler struct {
	auth  *service.AuthService
	brute *security.BruteStore
}

// TODO: Construtor do AuthHandler (injeção de dependência)
func NewAuthHandler(a *service.AuthService, b *security.BruteStore) *AuthHandler {
	return &AuthHandler{auth: a, brute: b}
}

// TODO: Payload esperado no login
type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// TODO: Login com logs + brute force por email e IP
func (h *AuthHandler) Login(c *gin.Context) {
	ip := c.ClientIP()
	log.Printf("endpoint=POST /login event=start ip=%s", ip)

	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("endpoint=POST /login event=bad_request ip=%s error=%v", ip, err)
		c.Status(http.StatusBadRequest)
		return
	}

	// TODO: chaves independentes para limitar ataques
	keyEmail := "bf:email:" + req.Email
	keyIP := "bf:ip:" + ip

	// TODO: bloqueia se passou do limite
	if ok, wait := h.brute.Allow(keyEmail); !ok {
		c.Header("Retry-After", wait.Round(time.Second).String())
		c.Status(http.StatusTooManyRequests)
		return
	}
	if ok, wait := h.brute.Allow(keyIP); !ok {
		c.Header("Retry-After", wait.Round(time.Second).String())
		c.Status(http.StatusTooManyRequests)
		return
	}

	// TODO: tenta autenticar
	token, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		// TODO: falha → incrementa contadores
		h.brute.Increment(keyEmail)
		h.brute.Increment(keyIP)
		log.Printf("endpoint=POST /login event=auth_failed ip=%s email=%s", ip, req.Email)
		c.Status(http.StatusUnauthorized)
		return
	}

	// TODO: sucesso → reseta
	h.brute.Reset(keyEmail)
	h.brute.Reset(keyIP)

	log.Printf("endpoint=POST /login event=auth_success ip=%s email=%s", ip, req.Email)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

//TODO:
//TODO: =====================================================================================================================
//TODO: DOCUMENT HANDLER (CRUD + DOWNLOAD SEGURO + LOGS)
//TODO: =====================================================================================================================
//TODO:

type DocumentHandler struct {
	svc *service.DocumentService // TODO: service central do CRUD
}

// TODO: Construtor do DocumentHandler
func NewDocumentHandler(s *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: s}
}

// TODO: CREATE → cria documento + upload
func (h *DocumentHandler) Create(c *gin.Context) {
	uid := c.GetInt64("user_id")
	title := c.PostForm("title")
	body := c.PostForm("body")
	file, hdr, _ := c.Request.FormFile("file")
	defer func() {
		if file != nil {
			file.Close()
		}
	}()

	log.Printf("endpoint=POST /documents event=start user_id=%d title_len=%d file=%v", uid, len(title), hdr != nil)

	doc, err := h.svc.Create(c.Request.Context(), uid, title, body, file, hdr)
	if err != nil {
		log.Printf("endpoint=POST /documents event=error user_id=%d err=%v", uid, err)
		c.Status(http.StatusBadRequest)
		return
	}

	log.Printf("endpoint=POST /documents event=created user_id=%d doc_id=%d", uid, doc.ID)
	c.JSON(http.StatusCreated, doc)
}

// TODO: LIST → lista documentos do usuário autenticado
func (h *DocumentHandler) List(c *gin.Context) {
	uid := c.GetInt64("user_id")
	log.Printf("endpoint=GET /documents event=start user_id=%d", uid)

	docs, err := h.svc.List(c.Request.Context(), uid)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	log.Printf("endpoint=GET /documents event=ok user_id=%d count=%d", uid, len(docs))
	c.JSON(http.StatusOK, docs)
}

// TODO: GET → retorna documento específico se autorizado
func (h *DocumentHandler) Get(c *gin.Context) {
	uid := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	log.Printf("endpoint=GET /documents/:id event=start user_id=%d doc_id=%d", uid, id)

	doc, err := h.svc.Get(c.Request.Context(), uid, id)
	if err != nil {
		log.Printf("endpoint=GET /documents/:id event=not_found user_id=%d doc_id=%d", uid, id)
		c.Status(http.StatusNotFound)
		return
	}

	log.Printf("endpoint=GET /documents/:id event=ok user_id=%d doc_id=%d", uid, id)
	c.JSON(http.StatusOK, doc)
}

// TODO: UPDATE → atualiza campos ou arquivo
func (h *DocumentHandler) Update(c *gin.Context) {
	uid := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	title := c.PostForm("title")
	body := c.PostForm("body")
	file, hdr, _ := c.Request.FormFile("file")
	defer func() {
		if file != nil {
			file.Close()
		}
	}()

	log.Printf("endpoint=PUT /documents/:id event=start user_id=%d doc_id=%d", uid, id)

	doc, err := h.svc.Update(c.Request.Context(), uid, id, title, body, file, hdr)
	if err != nil {
		log.Printf("endpoint=PUT /documents/:id event=error user_id=%d doc_id=%d err=%v", uid, id, err)
		c.Status(http.StatusBadRequest)
		return
	}

	log.Printf("endpoint=PUT /documents/:id event=ok user_id=%d doc_id=%d", uid, doc.ID)
	c.JSON(http.StatusOK, doc)
}

// TODO: DELETE → remove doc + arquivo físico
func (h *DocumentHandler) Delete(c *gin.Context) {
	uid := c.GetInt64("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	log.Printf("endpoint=DELETE /documents/:id event=start user_id=%d doc_id=%d", uid, id)

	err := h.svc.Delete(c.Request.Context(), uid, id)
	if err != nil {
		log.Printf("endpoint=DELETE /documents/:id event=error user_id=%d doc_id=%d err=%v", uid, id, err)
		c.Status(http.StatusBadRequest)
		return
	}

	log.Printf("endpoint=DELETE /documents/:id event=deleted user_id=%d doc_id=%d", uid, id)
	c.Status(http.StatusNoContent)
}

// TODO: DOWNLOAD → com proteção contra caminho transversal
func (h *DocumentHandler) Download(c *gin.Context) {
	uid := c.GetInt64("user_id")
	name := c.Param("storage_name")

	log.Printf("endpoint=GET /download/:storage_name event=start user_id=%d storage=%s", uid, name)

	f, disp, mime, err := h.svc.Download(c.Request.Context(), uid, name)
	if err != nil {
		log.Printf("endpoint=GET /download/:storage_name event=not_found user_id=%d storage=%s err=%v", uid, name, err)
		c.Status(http.StatusNotFound)
		return
	}

	log.Printf("endpoint=GET /download/:storage_name event=ok user_id=%d storage=%s", uid, name)
	c.Header("Content-Disposition", disp)
	c.DataFromReader(http.StatusOK, f.Size, mime, f.Reader, nil)
}
