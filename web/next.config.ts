import type { NextConfig } from "next";

const config: NextConfig = {
  poweredByHeader: false,
  // Genera un servidor autocontenido para la imagen de Docker (no cambia nada en local con npm run dev).
  output: "standalone",
  images: { unoptimized: true },
  // Solo para "npm run dev" abierto desde otro dominio (ej. ngrok en la demo). Separados por comas, sin https://.
  allowedDevOrigins: (process.env.DEV_ORIGENES ?? "").split(",").map((s) => s.trim()).filter(Boolean),
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          { key: "X-Frame-Options", value: "SAMEORIGIN" },
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          // Solo la ubicación (agencias cerca de mí). Las fotos usan el selector de archivos, no la cámara directa.
          { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=(self), payment=(), usb=()" },
          // Obliga a usar https por un año (el navegador lo ignora en http://localhost).
          { key: "Strict-Transport-Security", value: "max-age=31536000" },
        ],
      },
    ];
  },
};

export default config;
