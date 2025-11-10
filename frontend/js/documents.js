const API_BASE = "http://localhost:8089";

// Função de escaping (anti XSS)
function escapeHtml(s){
    return String(s)
        .replaceAll("&","&amp;").replaceAll("<","&lt;")
        .replaceAll(">","&gt;").replaceAll('"',"&quot;")
        .replaceAll("'","&#39;");
}

// Pega token armazenado
function getToken(){ return localStorage.getItem("secureapp_token"); }

// Redireciona se token não existir
function requireAuth(){ if(!getToken()){ location.href="index.html"; } }

// Wrapper para fetch autenticado
async function apiFetch(path, opts={}){
    const token = getToken();
    opts.headers = opts.headers || {};
    opts.headers["Authorization"] = "Bearer "+token;
    return fetch(API_BASE+path, opts);
}

document.addEventListener("DOMContentLoaded", ()=>{
    requireAuth();

    const list = document.getElementById("docsList");
    const createMsg = document.getElementById("createMsg");
    const modal = document.getElementById("editModal");
    const btnLogout = document.getElementById("btnLogout");

    btnLogout.onclick = ()=> { localStorage.removeItem("secureapp_token"); location.href="index.html"; };

    // ===================== LISTAR =====================
    async function loadDocs(){
        list.textContent = "Carregando...";
        const res = await apiFetch("/documents");
        if(res.status !== 200){ list.textContent="Falha ao carregar."; return; }
        renderDocs(await res.json());
    }

    function renderDocs(docs){
        list.innerHTML = "";
        if(!docs.length) return list.textContent="Nenhum documento.";

        docs.forEach(d=>{
            const title = escapeHtml(d.Title || "(sem título)");
            const body = escapeHtml(d.Body || "");
            const item = document.createElement("div");
            item.className="doc-item";

            item.innerHTML = `
               <div class="doc-info"><strong>${title}</strong><br>${body.slice(0,60)}...</div>
               <div class="doc-actions">
                   <button class="btn-secondary" data-download="${d.StorageName}" data-fn="${d.Filename}">Download</button>
                   <button class="btn-primary" data-edit="${d.ID}" data-title="${title}" data-body="${body}">Editar</button>
                   <button class="btn-secondary" data-del="${d.ID}">Excluir</button>
               </div>`;
            list.appendChild(item);
        });
    }

    // Delegação de eventos da lista
    list.addEventListener("click", async ev=>{
        const btn = ev.target;
        if(btn.dataset.download){
            const res = await apiFetch("/download/"+btn.dataset.download);
            const blob = await res.blob();
            const a = document.createElement("a");
            a.href = URL.createObjectURL(blob);
            a.download = btn.dataset.fn;
            a.click(); a.remove();
        }
        if(btn.dataset.edit){
            openEdit(btn.dataset.edit, btn.dataset.title, btn.dataset.body);
        }
        if(btn.dataset.del){
            if(!confirm("Confirmar exclusão?")) return;
            await apiFetch("/documents/"+btn.dataset.del, {method:"DELETE"});
            loadDocs();
        }
    });

    // ===================== CRIAR =====================
    document.getElementById("createForm").addEventListener("submit", async ev=>{
        ev.preventDefault();
        createMsg.textContent="";

        const title = document.getElementById("title").value.trim();
        const body = document.getElementById("body").value.trim();
        const file = document.getElementById("file").files[0];

        const banned = [" or ", " and ", "--", ";", "/*", "drop ", "truncate ", "select "];
        const low = (title+" "+body).toLowerCase();
        if(banned.some(s=>low.includes(s))) return createMsg.textContent="Entrada suspeita (Anti-SQLI).";

        const fd = new FormData();
        fd.append("title", title);
        fd.append("body", body);
        if(file) fd.append("file", file);

        const res = await apiFetch("/documents",{method:"POST",body:fd});
        if(res.status===201){ ev.target.reset(); loadDocs(); }
        else createMsg.textContent="Erro ao criar.";
    });

    // ===================== EDITAR (MODAL) =====================
    function openEdit(id,title,body){
        modal.classList.remove("hidden");
        document.getElementById("editId").value=id;
        document.getElementById("editTitle").value=title;
        document.getElementById("editBody").value=body;
    }

    document.getElementById("btnCancelEdit").onclick = ()=> modal.classList.add("hidden");

    document.getElementById("editForm").addEventListener("submit", async ev=>{
        ev.preventDefault();
        const id = document.getElementById("editId").value;
        const fd = new FormData();
        fd.append("title", document.getElementById("editTitle").value);
        fd.append("body", document.getElementById("editBody").value);
        await apiFetch("/documents/"+id, {method:"PUT", body:fd});
        modal.classList.add("hidden");
        loadDocs();
    });

    loadDocs();
});
