# 🖼️ Image Converter (React + Go)

A simple and modern **image converter web app** built with **React (Vite, TypeScript, Shadcn UI)** on the frontend and **Go** on the backend.
Users can upload images (`.png`, `.jpg`, `.jpeg`, `.webp`), choose output format and quality, and download the converted image.

---

## ✨ Features

- 📤 Upload image (`PNG`, `JPG`, `JPEG`, `WEBP`)
- 🔄 Convert between formats (`PNG`, `JPEG`, `WEBP`)
- ⚡ Choose quality levels:
  - **Best** (Lossless for PNG)
  - **High**
  - **Medium**
  - **Low**
- 🎨 Beautiful modern UI with drag & drop support
- ⬇️ Download converted images instantly
- 🖥️ Backend powered by Go for fast & efficient conversion

---

## 🛠️ Tech Stack

**Frontend**
- React (Vite + TypeScript)
- Shadcn UI + TailwindCSS
- Axios for API requests

**Backend**
- Go (net/http)
- Image processing with `image`, `jpeg`, `png`, `golang.org/x/image/webp`
- Graceful shutdown & middleware
- CORS support

---

## 📡 API Endpoint

### `POST /convert`

**Request**
Content-Type: `multipart/form-data`

**Fields:**
- `file`: image file
- `format`: target format (`png`, `jpeg`, `webp`)
- `quality`: quality setting (`best`, `high`, `medium`, `low`)

**Response**
- Converted image as `blob`


---

<p align="center"><h3 align="center">✨ Made with ❤️ by <b>Dibakar</b> ✨</h3></p>
