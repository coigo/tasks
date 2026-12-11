import { useEffect, useRef } from 'react';
import { Button } from '../Button';
import { DescricaoHtml } from '../DescricaoHtml';
import {
  COR_PRIORIDADE,
  ROTULO_COMPLEXIDADE,
  ROTULO_PRIORIDADE,
} from '../../constants/fila';
import type { FilaItem } from '../../schemas/fila';
import { formatarPrazo } from '../../utils/fila';

interface TarefaDetalheDialogProps {
  item: FilaItem;
  onFechar: () => void;
  onAssumir: () => void;
  assumirDesabilitado?: boolean;
  /** Oculta o botão Assumir (tarefa de outra pessoa). */
  somenteLeitura?: boolean;
}

export function TarefaDetalheDialog({
  item,
  onFechar,
  onAssumir,
  assumirDesabilitado = false,
  somenteLeitura = false,
}: TarefaDetalheDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, []);

  const campos: { rotulo: string; valor: string }[] = [
    { rotulo: 'Projeto', valor: item.projetoNome },
    ...(item.responsavelNome ? [{ rotulo: 'Responsável', valor: item.responsavelNome }] : []),
    ...(item.tipoDescricao ? [{ rotulo: 'Tipo', valor: item.tipoDescricao }] : []),
    ...(item.complexidade
      ? [{ rotulo: 'Complexidade', valor: ROTULO_COMPLEXIDADE[item.complexidade] }]
      : []),
    ...(item.prazo ? [{ rotulo: 'Prazo', valor: formatarPrazo(item.prazo) }] : []),
    ...(item.criadoPorNome ? [{ rotulo: 'Criada por', valor: item.criadoPorNome }] : []),
  ];

  return (
    <dialog
      ref={dialogRef}
      aria-labelledby="detalhe-tarefa-titulo"
      // Esc dispara "cancel" e depois "close"; o fechamento é tratado em onClose.
      onClose={onFechar}
      // Clique no backdrop chega com o próprio <dialog> como alvo.
      onClick={(e) => {
        if (e.target === e.currentTarget) e.currentTarget.close();
      }}
      className="m-auto w-full max-w-xl rounded-lg border border-gray-200 p-0 shadow-xl backdrop:bg-black/40"
    >
      <div className="p-5 space-y-4">
        <div className="space-y-2">
          <h2
            id="detalhe-tarefa-titulo"
            className="text-lg font-semibold text-gray-900 break-words"
          >
            {item.titulo}
          </h2>
          <span
            className={`inline-block text-xs font-medium px-2 py-0.5 rounded ${COR_PRIORIDADE[item.prioridade]}`}
          >
            Prioridade: {ROTULO_PRIORIDADE[item.prioridade]}
          </span>
        </div>

        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-3 text-sm">
          {campos.map((c) => (
            <div key={c.rotulo} className="min-w-0">
              <dt className="text-xs text-gray-500">{c.rotulo}</dt>
              <dd className="text-gray-900 break-words">{c.valor}</dd>
            </div>
          ))}
        </dl>

        <hr className="border-gray-200" />

        <div>
          <h3 className="text-sm font-medium text-gray-700 mb-1">Descrição</h3>
          {item.descricao ? (
            <DescricaoHtml
              html={item.descricao}
              className="text-sm text-gray-900 max-h-64 overflow-y-auto"
            />
          ) : (
            <p className="text-sm text-gray-500">Sem descrição.</p>
          )}
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={() => dialogRef.current?.close()}>
            Fechar
          </Button>
          {!somenteLeitura && (
            <Button onClick={onAssumir} disabled={assumirDesabilitado}>
              Assumir
            </Button>
          )}
        </div>
      </div>
    </dialog>
  );
}
