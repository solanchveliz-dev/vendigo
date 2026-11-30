-- "Continuar en mi celular": un código de un solo uso (en un QR) que SOLO permite subir las fotos de la
-- verificación de identidad de una tienda. No abre la sesión. Se guarda solo el hash del código.
CREATE TABLE IF NOT EXISTS traspasos_celular (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tienda_id   UUID NOT NULL REFERENCES tiendas(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,
    fotos       JSONB NOT NULL DEFAULT '{}',   -- {"frente": key, "reverso": key, "selfie": key}
    expira_en   TIMESTAMPTZ NOT NULL,
    usado       BOOLEAN NOT NULL DEFAULT false, -- se cierra al enviar la verificación o al crear otro QR
    creado_en   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS traspasos_celular_tienda ON traspasos_celular (tienda_id, creado_en DESC);
