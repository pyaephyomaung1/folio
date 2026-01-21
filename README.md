# Folio

Folio is a book management system built with **Go**, **Gin**, and **Gorm**.
It supports CRUD operations for authors, categories, and books, with stock management.

---

## Environment Variables

Folio uses environment variables for configuration.

### Required Variables

Create a `.env` file in the project root:

```env
DATABASE_URL=postgresql://username@localhost:5432/your_db_name
