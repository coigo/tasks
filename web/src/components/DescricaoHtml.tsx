import { useMemo } from 'react';
import DOMPurify from 'dompurify';

interface DescricaoHtmlProps {
  /** Descrição em HTML (editor rico) ou texto simples (criação rápida). */
  html: string;
  className?: string;
}

const PARECE_HTML = /<[a-z][\s\S]*>/i;

/** Renderiza a descrição de uma tarefa como HTML, sanitizado com DOMPurify. */
export function DescricaoHtml({ html, className = '' }: DescricaoHtmlProps) {
  const { limpo, ehHtml } = useMemo(() => {
    const ehHtml = PARECE_HTML.test(html);
    return { ehHtml, limpo: ehHtml ? DOMPurify.sanitize(html) : '' };
  }, [html]);

  // Texto simples: preserva quebras de linha sem interpretar marcação.
  if (!ehHtml) {
    return <p className={`whitespace-pre-wrap wrap-anywhere ${className}`}>{html}</p>;
  }

  return (
    <div
      className={`prose whitespace-pre-line wrap-anywhere [&_pre]:whitespace-pre-wrap ${className}`}
      dangerouslySetInnerHTML={{ __html: limpo }}
    />
  );
}
