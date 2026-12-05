import { useState } from 'react';
import { Button } from '../Button';
import type { EscopoFila } from '../../hooks/useFila';
import { TarefaDetalheDialog } from './TarefaDetalheDialog';
import type { FilaItem } from '../../schemas/fila';
import {
  COR_PRIORIDADE,
  ROTULO_COMPLEXIDADE,
  ROTULO_PRIORIDADE,
} from '../../constants/fila';

export type CriterioOrdenacao = 'prioridade' | 'antiguidade' | 'projeto';

export const CRITERIOS_ORDENACAO: { value: CriterioOrdenacao; label: string }[] = [
  { value: 'prioridade', label: 'Prioridade' },
  { value: 'antiguidade', label: 'Antiguidade' },
  { value: 'projeto', label: 'Projeto' },
];

export interface ProjetoOpcao {
  id: number;
  nome: string;
}

interface FilaListaProps {
  itens: FilaItem[];
  ordenarPor: CriterioOrdenacao;
  onOrdenarPorChange: (criterio: CriterioOrdenacao) => void;
  projetos?: ProjetoOpcao[];
  projetoId?: number | null;
  onProjetoChange?: (projetoId: number | null) => void;
  escopo?: EscopoFila;
  onEscopoChange?: (escopo: EscopoFila) => void;
  onAssumir: (id: number) => void;
  /** ID da tarefa cujo Assumir está em processamento. */
  assumindoId?: number | null;
  onCriarTarefa: () => void;
}

export function FilaLista({
  itens,
  ordenarPor,
  onOrdenarPorChange,
  projetos,
  projetoId = null,
  onProjetoChange,
  escopo = 'disponiveis',
  onEscopoChange,
  onAssumir,
  assumindoId = null,
  onCriarTarefa,
}: FilaListaProps) {
  const somenteLeitura = escopo === 'outros';
  const [detalhe, setDetalhe] = useState<FilaItem | null>(null);
  const selectClasse =
    'px-2 py-1 border border-gray-300 rounded-md bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary';

  return (
    <section aria-label="Fila de tarefas">
      <div className="flex flex-wrap items-center justify-between gap-3 mb-2">
        <h2 className="text-sm font-semibold text-gray-900">Fila</h2>
        <div className="flex flex-wrap items-center gap-3">
          {onEscopoChange && (
            <label className="flex items-center gap-2 text-xs text-gray-600">
              Exibir
              <select
                className={selectClasse}
                value={escopo}
                onChange={(e) => onEscopoChange(e.target.value as EscopoFila)}
              >
                <option value="disponiveis">Disponíveis</option>
                <option value="outros">Em andamento (outras pessoas)</option>
              </select>
            </label>
          )}
          {projetos && onProjetoChange && (
            <label className="flex items-center gap-2 text-xs text-gray-600">
              Projeto
              <select
                className={selectClasse}
                value={projetoId ?? ''}
                onChange={(e) => onProjetoChange(e.target.value ? Number(e.target.value) : null)}
              >
                <option value="">Todos</option>
                {projetos.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.nome}
                  </option>
                ))}
              </select>
            </label>
          )}
          <label className="flex items-center gap-2 text-xs text-gray-600">
            Ordenar por
            <select
              className={selectClasse}
              value={ordenarPor}
              onChange={(e) => onOrdenarPorChange(e.target.value as CriterioOrdenacao)}
            >
              {CRITERIOS_ORDENACAO.map((c) => (
                <option key={c.value} value={c.value}>
                  {c.label}
                </option>
              ))}
            </select>
          </label>
        </div>
      </div>

      {itens.length === 0 ? (
        <div className="py-6 text-center border border-dashed border-gray-300 rounded-md">
          {somenteLeitura ? (
            <p className="text-gray-500">Nenhuma tarefa em andamento com outras pessoas.</p>
          ) : (
            <>
              <p className="text-gray-500 mb-3">Não há tarefas disponíveis na fila.</p>
              <Button onClick={onCriarTarefa}>Criar tarefa</Button>
            </>
          )}
        </div>
      ) : (
        <ul className="divide-y divide-gray-100 bg-white rounded-lg border border-gray-200 px-4">
          {itens.map((item) => (
            <li
              key={item.id}
              className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 py-3"
            >
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-medium text-gray-900 break-words">{item.titulo}</span>
                  <span
                    className={`text-xs font-medium px-2 py-0.5 rounded ${COR_PRIORIDADE[item.prioridade]}`}
                  >
                    Prioridade: {ROTULO_PRIORIDADE[item.prioridade]}
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-x-3 text-xs text-gray-500 mt-0.5">
                  <span>{item.projetoNome}</span>
                  {somenteLeitura && item.responsavelNome && (
                    <span>Responsável: {item.responsavelNome}</span>
                  )}
                  {item.complexidade && (
                    <span>Complexidade: {ROTULO_COMPLEXIDADE[item.complexidade]}</span>
                  )}
                </div>
              </div>
              <div className="flex items-center gap-2 self-start sm:self-center shrink-0">
                <Button variant="secondary" size="sm" onClick={() => setDetalhe(item)}>
                  Ver detalhes
                </Button>
                {!somenteLeitura && (
                  <Button
                    size="sm"
                    onClick={() => onAssumir(item.id)}
                    isLoading={assumindoId === item.id}
                    disabled={assumindoId !== null}
                  >
                    Assumir
                  </Button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}

      {detalhe && (
        <TarefaDetalheDialog
          item={detalhe}
          onFechar={() => setDetalhe(null)}
          onAssumir={() => {
            onAssumir(detalhe.id);
            setDetalhe(null);
          }}
          assumirDesabilitado={assumindoId !== null}
          somenteLeitura={somenteLeitura}
        />
      )}
    </section>
  );
}
