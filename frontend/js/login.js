// ================= CONFIG =================
// Endereço da API backend
const API_BASE = "http://localhost:8089";

// Chave usada no sessionStorage para salvar tentativas
const LOGIN_ATTEMPT_KEY = "login_attempts";

// ================= FUNÇÕES DE SEGURANÇA =================

// Função simples de detecção de SQL Injection (front)
// * Isso não substitui validação no backend (nós também temos lá)
function isSuspicious(input){
    const s = (input || "").toLowerCase();
    const patterns = [" or ", " and ", "--", ";", "/*", "*/", "drop ", "truncate ", "insert ", "update ", "select "];
    return patterns.some(p => s.includes(p));
}

// Retorna tentativas armazenadas
function getAttempts(){
    const raw = sessionStorage.getItem(LOGIN_ATTEMPT_KEY);
    return raw ? JSON.parse(raw) : { count:0, blockedUntil:0 };
}

// Salva tentativas
function setAttempts(obj){
    sessionStorage.setItem(LOGIN_ATTEMPT_KEY, JSON.stringify(obj));
}

// ================= LÓGICA DE LOGIN =================
document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("loginForm");
    const msg = document.getElementById("msg");
    const btn = document.getElementById("btnLogin");

    // Verifica se o usuário já está bloqueado no front-end
    const attempts = getAttempts();
    if(attempts.blockedUntil && Date.now() < attempts.blockedUntil){
        const sec = Math.ceil((attempts.blockedUntil - Date.now()) / 1000);
        msg.textContent = `Login bloqueado localmente por ${sec}s`;
        btn.disabled = true;
    }

    form.addEventListener("submit", async (e)=>{
        e.preventDefault();
        msg.textContent = "";

        const email = document.getElementById("email").value.trim();
        const password = document.getElementById("password").value;

        // Validação anti-injection no front
        if(isSuspicious(email) || isSuspicious(password)){
            msg.textContent = "Entrada inválida detectada — tente novamente sem comandos suspeitos.";
            return;
        }

        // Checar rate limit local (proteção adicional)
        const st = getAttempts();
        if(st.blockedUntil && Date.now() < st.blockedUntil){
            msg.textContent = "Muitas tentativas — aguarde para tentar novamente.";
            return;
        }

        btn.disabled = true;

        try {
            // Envia para API
            const res = await fetch(`${API_BASE}/login`, {
                method:"POST",
                headers:{"Content-Type":"application/json"},
                body:JSON.stringify({ email, password })
            });

            if(res.status === 200){
                // Login OK → salva token
                const data = await res.json();
                localStorage.setItem("secureapp_token", data.token);

                // Zera tentativas locais
                setAttempts({count:0, blockedUntil:0});

                // Redireciona para o CRUD
                location.href = "documents.html";
                return;
            }
            else if(res.status === 429){
                // Servidor bloqueou → respeitar Retry-After
                const retry = res.headers.get("Retry-After");
                msg.textContent = `Muitas tentativas. Tente novamente após ${retry}s`;
            }
            else {
                // Credenciais incorretas → incrementa tentativa local
                st.count++;
                if(st.count >= 5){
                    st.blockedUntil = Date.now() + (10 * 60 * 1000);
                    msg.textContent = "Muitas tentativas — bloqueado por 10 minutos.";
                } else {
                    msg.textContent = "Email ou senha incorretos.";
                }
                setAttempts(st);
            }

        } catch {
            msg.textContent = "Falha de conexão com o servidor.";
        } finally {
            btn.disabled = false;
        }
    });
});
