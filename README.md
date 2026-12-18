# 🚀 Mini ERP API - Golang

> 💡 **Nota Importante para Recrutadores:** Todo o código desta aplicação é escrito e estruturado por Inteligência Artificial (**Antigravity** da Google DeepMind). O desenvolvedor (**Joaby**) atua como o guia humano, piloto e arquiteto do projeto — definindo requisitos, debatendo caminhos, conversando sobre decisões de design de software e orientando na depuração e correção de bugs. O histórico de commits e diálogos documenta essa parceria em detalhes.

> **Status do Projeto:** 🏗️ Em Desenvolvimento / Concepção

Uma API RESTful robusta, performática e escalável desenvolvida em **Go (Golang)** para servir como o núcleo de um ecossistema de **Mini ERP (Enterprise Resource Planning)**. A API será hospedada na plataforma **Render** e consumida por um front-end independente (a ser desenvolvido posteriormente).

---

## 🗺️ Visão Geral e Módulos do Sistema

O objetivo deste Mini ERP é fornecer uma base sólida para a gestão de micro e pequenas empresas. O sistema será composto pelos seguintes módulos principais:

### 👥 1. Cadastro de Clientes e Fornecedores (CRM Simplificado)
* Cadastro completo de clientes (Pessoa Física/Jurídica).
* Histórico de compras por cliente.
* Gestão de fornecedores parceiros.

### 📦 2. Controle de Estoque e Catálogo de Produtos
* Cadastro de produtos com SKU, código de barras, preço de custo, preço de venda e margem de lucro.
* Controle de estoque mínimo e alertas de reposição.
* Histórico de movimentações de estoque (entradas por compra, saídas por venda, ajustes manuais).

### 🛒 3. Gestão de Vendas (Pedidos)
* Fluxo completo de pedidos: Orçamento -> Aprovado -> Faturado -> Cancelado.
* Cálculo automático de totais, descontos e impostos simplificados.
* Associação de clientes e produtos a cada venda.

### 💰 4. Financeiro Simplificado
* Fluxo de Contas a Receber (gerado automaticamente a partir de vendas faturadas).
* Fluxo de Contas a Pagar (gerado a partir de compras ou inserções manuais).
* Fluxo de caixa básico.

---

## 🛠️ Stack Tecnológica

O projeto foi projetado utilizando tecnologias modernas e eficientes do ecossistema Go:

* **Linguagem:** [Go (Golang) 1.26+](https://go.dev/) (foco em performance, concorrência nativa e baixo consumo de recursos).
* **Framework Web / Roteador:** [Echo v5](https://echo.labstack.com/) para roteamento limpo e middlewares.
* **Banco de Dados:** [PostgreSQL](https://www.postgresql.org/) (Supabase / Neon / local) para garantir a integridade dos dados financeiros e de estoque.
* **Persistência:** SQL puro com [pgx/v5 (`pgxpool`)](https://github.com/jackc/pgx) para consultas performáticas e controle total das queries.
* **Segurança:** Autenticação via **JWT** (`golang-jwt/jwt/v5`) + **RBAC** (`ADMIN`, `USER`, `SUPER_ADMIN`) e isolamento multi-tenant.
* **Migrações:** Scripts SQL em `migrations/` (`up` e `down`) para controle de versão do esquema do banco de dados.
* **Documentação:** [Swagger / OpenAPI](https://swagger.io/) (`echo-swagger/v2`) para testes e integração com o front-end.
* **Containers & Hospedagem:** [Docker](https://www.docker.com/) e [Render](https://render.com/) para deploy contínuo da API.

---

## 🏛️ Arquitetura do Software

Para demonstrar qualidade técnica voltada para o mercado de trabalho, utilizaremos os princípios da **Clean Architecture** (Arquitetura Limpa) e **Domain-Driven Design (DDD)** simplificado. 

A estrutura de pastas seguirá o padrão clássico da comunidade Go:

```text
├── cmd/
│   └── api/
│       └── main.go         # Ponto de entrada da aplicação e injeção de dependências
├── internal/
│   ├── auth/               # Módulo de Autenticação, Tenants e Usuários (Concluído)
│   ├── contact/            # Módulo de Contatos - Clientes e Fornecedores (Concluído)
│   ├── product/            # Módulo de Produtos e Categorias
│   ├── inventory/          # Módulo de Estoque
│   ├── sale/               # Módulo de Vendas e PDV
│   ├── finance/            # Módulo Financeiro
│   └── middleware/         # Middlewares transversais (JWT Auth, RBAC)
├── migrations/             # Scripts SQL de criação/reversão do schema
├── docs/                   # Documentação Swagger/OpenAPI gerada
├── architecture/           # Mapas de arquitetura, banco e segurança
├── decisions/              # ADRs (Decisões de Arquitetura)
├── tasks/                  # Roadmaps e checklists por módulo
├── Dockerfile              # Imagem de produção
└── README.md
```

### Princípios Aplicados:
1. **Independência de Frameworks:** A regra de negócio não depende de bibliotecas externas de entrega (HTTP).
2. **Testabilidade:** O código é estruturado de forma a facilitar testes unitários e de integração utilizando mocks.
3. **Inversão de Dependência:** O domínio dita as interfaces, a infraestrutura apenas as implementa.

---

## 🚀 Como Executar o Projeto Localmente

### Pré-requisitos
* [Go 1.26+](https://go.dev/dl/) instalado.
* Banco de dados **PostgreSQL** (local, Supabase ou Neon).

### Passos
1. Clone o repositório:
   ```bash
   git clone https://github.com/jrdev-3/mini-erp-backend.git
   cd mini-erp-backend
   ```
2. Configure as variáveis de ambiente criando um arquivo `.env` com base no `.env.example` (`DATABASE_URL`, `JWT_SECRET`, `PORT`, `APP_ENV`).
3. Aplique o schema inicial no PostgreSQL usando `migrations/000001_initialize_schema.up.sql`.
4. Rode a aplicação em modo de desenvolvimento:
   ```bash
   go run cmd/api/main.go
   ```
5. Acesse a documentação Swagger em `http://localhost:8080/swagger/index.html` (disponível quando `APP_ENV` != `production`).

---

## 📈 Integração Contínua & Deploy (Render)

A API será configurada para deploy automático no **Render** conectado ao branch `main` do GitHub.
Toda alteração integrada à branch principal disparará um build automático e o deploy da nova versão da aplicação, garantindo uma esteira de entrega contínua (CD).

---

## 🤝 Desenvolvimento Orientado a IA e Engenharia de Prompt

Este projeto serve também como um caso de estudo sobre como um engenheiro de software pode atuar em parceria com Inteligências Artificiais avançadas. O repositório documenta de forma transparente (através do histórico de commits e mensagens) a colaboração ativa entre o desenvolvedor (guiando as decisões de design, requisitos e regras de negócio) e o assistente **Antigravity** (responsável por propor arquitetura, gerar boilerplate, implementar lógica e realizar refatorações).

---

## 🧠 Direcionamento Técnico do Piloto Humano

Ao contrário de projetos onde a IA toma todas as decisões de forma autônoma, a arquitetura e a seleção de stack deste Mini ERP foram inteiramente desenhadas e justificadas pelas decisões técnicas do desenvolvedor (**Joaby**), com base em sua experiência prática. A IA atuou estritamente sob as seguintes diretrizes e defesas técnicas estabelecidas pelo piloto:

1. **Escolha Consciente de Go (Golang) para o Backend:**
   - **Previsibilidade e Rigidez:** A ausência de "mágicas implícitas" em runtime no Go, somada ao seu compilador estritamente rígido (que previne falhas graves de execução antes de irem para produção), cria uma sintaxe extremamente previsível que otimiza de forma única o desenvolvimento conjunto com Inteligências Artificiais.
   - **Eficiência Computacional:** A compilação para binário nativo com baixíssimo consumo de recursos (RAM e CPU) possibilita rodar a API de forma econômica.
   - **Segurança de Dependências:** O ecossistema de dependências enxuto minimiza o risco de segurança na cadeia de suprimentos (*supply chain*).

2. **Escolha Consciente do Supabase (PostgreSQL) para Persistência:**
   - **Robustez Relacional:** O uso do PostgreSQL como base é inegociável para garantir a consistência transacional (ACID) requerida por regras de negócio de um ERP (estoque e fluxos financeiros).
   - **Viabilidade de Hospedagem:** A escolha pelo Supabase permite usufruir da solidez do Postgres na nuvem aproveitando a cota gratuita da plataforma, ideal para viabilizar projetos de portfólio sem custo financeiro inicial.

---
Criado com ❤️ por [Joaby Rodrigues da Silva](https://github.com/jrdev-3) em colaboração com Antigravity (Google DeepMind).

