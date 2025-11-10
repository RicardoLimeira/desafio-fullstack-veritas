# 🧩 Desafio Fullstack Veritas — Mini Kanban de Tarefas

Este projeto foi desenvolvido como parte do **Desafio Fullstack da Veritas**, com o objetivo de implementar um **mini Kanban de tarefas** utilizando **React (frontend)** e **Go (backend)**, com comunicação via **API REST**.

---

## 🚀 Tecnologias Utilizadas

### **Frontend**
- React 19 + Vite  
- Hooks e estados locais (`useState`, `useEffect`)  
- Comunicação via `fetch` com o backend  
- CSS modular (estilo simples e responsivo)

### **Backend**
- Go 1.25  
- `net/http` para rotas REST  
- `github.com/rs/cors` para configuração de CORS  
- Armazenamento em memória (slice de `Task`)

---

## 🗂️ Estrutura do Projeto

desafio-fullstack-veritas/
│
├── backend/
│ ├── go.mod
│ ├── go.sum
│ ├── handlers.go
│ ├── main.go
│ └── models.go
│
├── docs/
│ ├── user-flow.png
│ └── data-flow.png (opcional)
│
├── frontend/
│ ├── node_modules/
│ ├── public/
│ └── src/
│ ├── components/
│ │ ├── TaskCard.js
│ │ ├── TaskColumn.js
│ │ └── TaskForm.js
│ ├── App.js
│ └── api.js
│
└── README.md

yaml
Copiar código

---

## ⚙️ Como Executar

### **1️⃣ Backend (Go)**

Dentro da pasta `/backend`:

```bash
go mod tidy
go run .
O servidor iniciará em:
➡️ http://localhost:8080

2️⃣ Frontend (React)
Dentro da pasta /frontend:

bash
Copiar código
npm install
npm run dev
O aplicativo estará disponível em:
➡️ http://localhost:5173

📡 API Endpoints
Método	Endpoint	Descrição
GET	/tasks	Lista todas as tarefas
POST	/tasks	Cria uma nova tarefa
PUT	/tasks/{id}	Atualiza uma tarefa
DELETE	/tasks/{id}	Exclui uma tarefa

🧾 Exemplo de JSON
json
Copiar código
{
  "id": 1,
  "title": "Estudar Go",
  "description": "Revisar handlers e rotas",
  "status": "A Fazer"
}
🧠 Decisões Técnicas
O backend foi implementado em Go puro, utilizando apenas net/http e a biblioteca rs/cors para controle de CORS.

Os dados são armazenados em memória para simplificar o MVP, com possibilidade futura de persistência em JSON.

O frontend usa React com Vite, priorizando simplicidade e feedbacks imediatos.

As colunas fixas (“A Fazer”, “Em Progresso”, “Concluídas”) representam o fluxo de tarefas de forma clara e intuitiva.

⚠️ Limitações Conhecidas
Em alguns ambientes locais, o CORS pode falhar ao executar a requisição OPTIONS pré-flight (como no PowerShell ou Vite Dev Server).
✅ O backend já trata corretamente o CORS via github.com/rs/cors, o erro pode ser isolado ao ambiente de execução.

Não há persistência de dados (ao reiniciar o backend, as tarefas são resetadas).

O sistema ainda não possui drag and drop, apenas movimentação lógica entre colunas.

💡 Melhorias Futuras
Persistência em arquivo JSON ou banco de dados leve (SQLite).

Implementar drag and drop entre colunas.

Criação de testes automatizados com Go e Jest.

Adicionar Docker para padronizar o ambiente de execução.

Melhorar feedback visual (toasts, loaders e validações em tempo real).

🔄 Fluxos do Sistema
👤 User Flow
Representa as principais ações do usuário dentro do sistema Kanban.
📁 Arquivo: /docs/user-flow.png

🧭 Data Flow (opcional)
Demonstra como os dados trafegam entre o Frontend (React), o Backend (Go) e o armazenamento em memória.
📁 Arquivo: /docs/data-flow.png

🧠 Decisões Técnicas (Resumo)
O Go foi escolhido pelo desempenho e facilidade em expor APIs RESTful simples.

O React foi utilizado para fornecer uma UI reativa e modular.

O armazenamento foi mantido em memória para simplificar o MVP.

Opcionalmente, poderia persistir as tarefas em storage.json.

🧾 Licença
Este projeto foi desenvolvido exclusivamente para fins de avaliação técnica no processo seletivo da
Veritas Consultoria Empresarial – Florianópolis, 2025.

✍️ Autor
Ricardo Limeira
💻 Estudante de Análise e Desenvolvimento de Sistemas
💼 Foco em Desenvolvimento Web Fullstack
📧 Ricardolimeiradev@gmail.com
🌐 github.com/RicardoLimeira

🏁 Conclusão
Mesmo enfrentando um pequeno desafio técnico relacionado ao CORS em ambiente local, o projeto demonstra domínio sobre:

Estrutura RESTful em Go

Integração com React

Organização modular e boas práticas

Clareza técnica e planejamento de melhorias

Este projeto cumpre o escopo proposto no Desafio Fullstack Veritas e mostra minha capacidade de construir aplicações web completas, documentadas e bem estruturadas.