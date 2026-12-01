import Link from "next/link";

// Va justo debajo del botón "Crear cuenta": crear la cuenta es aceptar (se muestra antes de tocarlo).
// Lo usan el registro con correo y el registro con Google, para que digan lo mismo.
export function AvisoTerminos() {
  return (
    <p className="text-center text-xs leading-relaxed text-gris">
      Al crear tu cuenta aceptas los{" "}
      <Link href="/terminos" target="_blank" className="font-bold text-pino hover:underline">
        términos
      </Link>{" "}
      y la{" "}
      <Link href="/privacidad" target="_blank" className="font-bold text-pino hover:underline">
        política de privacidad
      </Link>
      .
    </p>
  );
}
