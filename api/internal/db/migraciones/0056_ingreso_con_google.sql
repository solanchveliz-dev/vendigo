-- Ingreso con Google (OpenID Connect).
-- google_sub: identificador fijo de la cuenta de Google (no cambia aunque cambie el correo).
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS google_sub TEXT UNIQUE;

-- Cada ida a Google lleva un "state" de un solo uso (contra falsificación de la vuelta), un "nonce"
-- (contra reutilizar la identidad) y el verificador PKCE. Se guarda solo el hash del state.
CREATE TABLE IF NOT EXISTS oauth_estados (
    state_hash  TEXT PRIMARY KEY,
    nonce       TEXT NOT NULL,
    verificador TEXT NOT NULL,
    usuario_id  UUID REFERENCES usuarios(id) ON DELETE CASCADE, -- con valor: vincular Google a esta cuenta
    expira_en   TIMESTAMPTZ NOT NULL,
    usado       BOOLEAN NOT NULL DEFAULT false
);

-- Registro con Google a medio camino: falta elegir comprar o vender (y el celular). Solo el hash del token.
CREATE TABLE IF NOT EXISTS registros_google (
    token_hash TEXT PRIMARY KEY,
    google_sub TEXT NOT NULL,
    email      TEXT NOT NULL,
    nombre     TEXT NOT NULL,
    expira_en  TIMESTAMPTZ NOT NULL,
    usado      BOOLEAN NOT NULL DEFAULT false
);
