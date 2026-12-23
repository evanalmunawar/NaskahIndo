# Arsitektur

`.nsk` → lexer → parser → checker → codegen (C) → GCC/Clang → executable

Setiap tahap ada di paketnya sendiri di `internal/`.
