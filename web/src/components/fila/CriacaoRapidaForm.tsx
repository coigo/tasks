import { useRef, useState, type FormEvent } from 'react';
import { Button } from '../Button';
import { FormInput } from '../FormInput';
import { FormSelect } from '../FormSelect';
import type { Complexidade, Prioridade } from '../../schemas/tarefa';

export interface CriacaoRapidaPayload {
  titulo: string;
  projetoId: number;
  prioridade?: Prioridade;
  complexidade?: Complexidade;
  descricao?: string;
}

interface CriacaoRapidaFormProps {
  projetos: { id: number; nome: string }[];
  /** Deve rejeitar a promise em caso de erro, para manter os campos preenchidos. */
  onSubmit: (payload: CriacaoRapidaPayload) => Promise<unknown>;
  isLoading?: boolean;
}

const niveis = [
  { value: 'baixa', label: 'Baixa' },
  { value: 'media', label: 'Média' },
  { value: 'alta', label: 'Alta' },
];

export function CriacaoRapidaForm({ projetos, onSubmit, isLoading }: CriacaoRapidaFormProps) {
  const tituloRef = useRef<HTMLInputElement>(null);
  const [titulo, setTitulo] = useState('');
  const [projetoId, setProjetoId] = useState('');
  const [expandido, setExpandido] = useState(false);
  const [prioridade, setPrioridade] = useState('');
  const [complexidade, setComplexidade] = useState('');
  const [descricao, setDescricao] = useState('');
  const [erroTitulo, setErroTitulo] = useState('');
  const [erroProjeto, setErroProjeto] = useState('');

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (isLoading) return;

    const tituloLimpo = titulo.trim();
    const eTitulo = tituloLimpo ? '' : 'O título é obrigatório';
    const eProjeto = projetoId ? '' : 'Selecione um projeto';
    setErroTitulo(eTitulo);
    setErroProjeto(eProjeto);
    if (eTitulo) {
      tituloRef.current?.focus();
      return;
    }
    if (eProjeto) return;

    const payload: CriacaoRapidaPayload = { titulo: tituloLimpo, projetoId: Number(projetoId) };
    if (prioridade) payload.prioridade = prioridade as Prioridade;
    if (complexidade) payload.complexidade = complexidade as Complexidade;
    if (descricao.trim()) payload.descricao = descricao.trim();

    try {
      await onSubmit(payload);
    } catch {
      return; // erro exibido pelo chamador; mantém os campos
    }
    setTitulo('');
    setPrioridade('');
    setComplexidade('');
    setDescricao('');
    tituloRef.current?.focus();
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-3" noValidate>
      <div className="grid grid-cols-1 sm:grid-cols-[1fr_14rem_auto] gap-3 sm:items-start">
        <FormInput
          ref={tituloRef}
          placeholder="Título da nova tarefa"
          aria-label="Título"
          value={titulo}
          onChange={(e) => {
            setTitulo(e.target.value);
            if (erroTitulo) setErroTitulo('');
          }}
          error={erroTitulo}
        />
        <FormSelect
          aria-label="Projeto"
          value={projetoId}
          onChange={(e) => {
            setProjetoId(e.target.value);
            if (erroProjeto) setErroProjeto('');
          }}
          options={projetos.map((p) => ({ value: p.id, label: p.nome }))}
          error={erroProjeto}
        />
        <Button type="submit" isLoading={isLoading}>
          Criar tarefa
        </Button>
      </div>

      <button
        type="button"
        className="text-sm text-primary hover:underline"
        aria-expanded={expandido}
        onClick={() => setExpandido((v) => !v)}
      >
        {expandido ? 'Menos detalhes' : 'Mais detalhes'}
      </button>

      {expandido && (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <FormSelect
            label="Prioridade"
            value={prioridade}
            onChange={(e) => setPrioridade(e.target.value)}
            options={niveis}
          />
          <FormSelect
            label="Complexidade"
            value={complexidade}
            onChange={(e) => setComplexidade(e.target.value)}
            options={niveis}
          />
          <div className="sm:col-span-2 space-y-1.5">
            <label className="block text-sm font-medium text-gray-700">Descrição</label>
            <textarea
              rows={3}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
              value={descricao}
              onChange={(e) => setDescricao(e.target.value)}
            />
          </div>
        </div>
      )}
    </form>
  );
}
