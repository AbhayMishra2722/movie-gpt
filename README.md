# 🎬 MovieGPT – AI-Powered Movie Discovery App

MovieGPT is a full-stack web application built entirely in **Go (Golang)** that allows users to discover movies using natural language queries powered by AI.

It combines **AI-generated recommendations** with **real movie data** to create a seamless movie exploration experience.

---

## 🚀 Features

* 🔍 **AI-powered movie search** using natural language
* 🎬 **Dynamic movie suggestions** (e.g., "movies like Interstellar")
* ⚡ Fast backend built with **Golang + Gorilla Mux**
* 🧠 AI integration using **Gemini API**
* 🎥 Movie data fetched from **TMDB API** *(optional upgrade)*
* 🗂️ Clean architecture using **MVC pattern**
* 🌐 Server-rendered UI using **html/template**
* 🛢️ MongoDB integration for future features (watchlist, users)

---

## 🏗️ Tech Stack

* **Backend:** Go (Golang)
* **Routing:** Gorilla Mux
* **Templates:** html/template
* **Database:** MongoDB Atlas
* **AI API:** Google Gemini API
* **Movie API:** TMDB API
* **HTTP Client:** net/http

---

## 📁 Project Structure

```
moviegpt/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── controllers/
│   ├── services/
│   ├── database/
│   ├── routes/
│   └── middleware/
│
├── web/
│   ├── templates/
│   └── static/
│
├── .env
├── go.mod
└── README.md
```

---

## ⚙️ Setup Instructions

### 1. Clone the repository

```bash
git clone https://github.com/your-username/moviegpt.git
cd moviegpt
```

---

### 2. Create `.env` file

```
PORT=8080
OPENAI_API_KEY=your_gemini_api_key
MONGO_URI=your_mongodb_connection_string
```

---

### 3. Install dependencies

```bash
go mod tidy
```

---

### 4. Run the server

```bash
go run cmd/server/main.go
```

---

### 5. Open in browser

```
http://localhost:8080
```

---

## 🧠 How It Works

1. User enters a query like:

   ```
   movies like Interstellar
   ```

2. Backend sends request to Gemini API

3. AI returns a structured list of movies

4. (Optional) TMDB API fetches movie details like posters & ratings

5. Results are rendered dynamically in HTML

---

## 📸 Screenshots *(Add later)*

* Home Page
* Search Results
* Movie Cards UI

---

## 🔒 Environment Variables

| Variable         | Description               |
| ---------------- | ------------------------- |
| `PORT`           | Server port               |
| `OPENAI_API_KEY` | Gemini API key            |
| `MONGO_URI`      | MongoDB connection string |

---

## 🚧 Future Improvements

* 🔐 User authentication (JWT)
* ❤️ Watchlist feature (MongoDB)
* 🎬 Netflix-style UI with posters
* 🔄 Multi-AI provider support
* 📱 Responsive frontend

---

## 💡 Learnings

* Building full-stack apps in Go
* Integrating external APIs (AI + Movie DB)
* Handling API errors & debugging
* Designing scalable backend architecture

---

## 🤝 Contributing

Pull requests are welcome. For major changes, please open an issue first.

---

## 📜 License

This project is open-source and available under the MIT License.

---

## ⭐ Support

If you like this project, give it a ⭐ on GitHub!

---
