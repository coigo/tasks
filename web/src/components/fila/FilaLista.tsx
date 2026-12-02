import { Button } from '../Button';
import type { FilaItem } from '../../schemas/fila';
import type { Complexidade, Prioridade } from '../../schemas/tarefa';

export type CriterioOrdenacao = 'prioridade' | 'antiguidade' | 'projeto';

export const CRITERIOS_ORDENACAO: { value: CriterioOrdenacao; label: string }[] = [
  { value: 'prioridade', label: 'Prioridade' },
  { value: 'antiguidade', label: 'Antiguidade' },
  { value: 'projeto', label: 'Projeto' },
];

const ROTULO_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'Baixa',
  media: 'Média',
  alta: 'Alta',
};

const COR_PRIORIDADE: Record<Prioridade, string> = {
  baixa: 'bg-gray-100 text-gray-700',
  media: 'bg-yellow-100 text-yellow-800',
  alta: 'bg-red-100 text-red-700',
};

const ROTULO_COMPLEXIDADE: Record<Complexidade, string> = {
  baixa: 'Baixa',
  media: 'Média',
  alta: 'Alta',
};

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
  onAssumir: (id: number) => void;
  /** ID da tarefa cujo Assumir está em processamento. */
  assumindoId?: number | null;
  /** Desabilita todos os botões Assumir (ex.: usuário já possui tarefa atual). */
  assumirDesabilitado?: boolean;
  onCriarTarefa: () => void;
}

export function FilaLista({
  itens,
  ordenarPor,
  onOrdenarPorChange,
  projetos,
  projetoId = null,
  onProjetoChange,
  onAssumir,
  assumindoId = null,
  assumirDesabilitado = false,
  onCriarTarefa,
}: FilaListaProps) {
  const selectClasse =
    'px-2 py-1.5 border border-gray-300 rounded-lg bg-white text-sm focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary';

  return (
    <section aria-label="Fila de tarefas">
      <div className="flex flex-wrap items-center justify-between gap-3 mb-3">
        <h2 className="text-lg font-semibold text-gray-800">Fila</h2>
        <div className="flex flex-wrap items-center gap-3">
          {projetos && onProjetoChange && (
            <label className="flex items-center gap-2 text-sm text-gray-600">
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
          <label className="flex items-center gap-2 text-sm text-gray-600">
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
        <div className="py-8 text-center border border-dashed border-gray-300 rounded-lg">
          <p className="text-gray-500 mb-3">Não há tarefas disponíveis na fila.</p>
          <Button onClick={onCriarTarefa}>Criar tarefa</Button>
        </div>
      ) : (
        <ul className="divide-y divide-gray-100 border-y border-gray-100">
          {itens.map((item) => (
            <li
              key={item.id}
              className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 py-3"
            >
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-medium text-gray-900 break-words">{item.titulo}</span>
                  <span
                    className={`text-xs font-medium px-2 py-0.5 rounded-full ${COR_PRIORIDADE[item.prioridade]}`}
                  >
                    Prioridade: {ROTULO_PRIORIDADE[item.prioridade]}
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-x-3 text-sm text-gray-500 mt-0.5">
                  <span>{item.projetoNome}</span>
                  {item.complexidade && (
                    <span>Complexidade: {ROTULO_COMPLEXIDADE[item.complexidade]}</span>
                  )}
                </div>
                {item.descricaoResumo && (
                  <p className="text-sm text-gray-600 mt-1 break-words">{item.descricaoResumo}</p>
                )}
              </div>
              <Button
                size="sm"
                className="self-start sm:self-center shrink-0"
                onClick={() => onAssumir(item.id)}
                isLoading={assumindoId === item.id}
                disabled={assumirDesabilitado || assumindoId !== null}
              >
                Assumir
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
