import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { Card } from '../components/Card';
import { Button } from '../components/Button';
import { FormSelect } from '../components/FormSelect';
import { useApiData, useMutate } from '../hooks/useApi';
import toast from 'react-hot-toast';

interface Situacao {
  id: number;
  descricao: string;
  encerra_tarefa: boolean;
}

interface FilaConfiguracao {
  situacaoEmAndamentoId: number | null;
  situacaoDisponivelId: number | null;
  situacaoConclusaoId: number | null;
}

const paraNumero = (valor: string): number | null => (valor === '' ? null : Number(valor));

function mensagemErro(err: unknown): string {
  const data = (err as { response?: { data?: { error?: string; message?: string } } })?.response?.data;
  return data?.error || data?.message || 'Erro ao salvar configuração da fila';
}

export function ConfiguracaoFila() {
  const { data: situacoes, isLoading: carregandoSituacoes } = useApiData<Situacao[]>({
    url: '/tarefas-situacoes',
  });
  const { data: configuracao, isLoading: carregandoConfig } = useApiData<FilaConfiguracao>({
    url: '/fila-configuracao',
  });
  const { execute: salvar, isLoading: salvando } = useMutate('/fila-configuracao', 'put');

  const [emAndamento, setEmAndamento] = useState('');
  const [disponivel, setDisponivel] = useState('');
  const [conclusao, setConclusao] = useState('');

  useEffect(() => {
    if (!configuracao) return;
    setEmAndamento(configuracao.situacaoEmAndamentoId?.toString() ?? '');
    setDisponivel(configuracao.situacaoDisponivelId?.toString() ?? '');
    setConclusao(configuracao.situacaoConclusaoId?.toString() ?? '');
  }, [configuracao]);

  const abertas = (situacoes ?? []).filter((s) => !s.encerra_tarefa);
  const encerradas = (situacoes ?? []).filter((s) => s.encerra_tarefa);
  const opcoes = (lista: Situacao[]) => lista.map((s) => ({ value: s.id, label: s.descricao }));

  const handleSalvar = async (e: React.FormEvent) => {
    e.preventDefault();
    const preenchidos = [emAndamento, disponivel, conclusao].filter((v) => v !== '');
    if (new Set(preenchidos).size !== preenchidos.length) {
      toast.error('As três situações devem ser distintas');
      return;
    }
    try {
      await salvar({
        situacaoEmAndamentoId: paraNumero(emAndamento),
        situacaoDisponivelId: paraNumero(disponivel),
        situacaoConclusaoId: paraNumero(conclusao),
      });
      toast.success('Configuração da fila salva');
    } catch (err) {
      toast.error(mensagemErro(err));
    }
  };

  const carregando = carregandoSituacoes || carregandoConfig;

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-xl font-semibold text-gray-900">Configuração da Fila</h1>
        <p className="text-gray-500">
          Defina quais situações a fila usa ao assumir, devolver e concluir tarefas.{' '}
          <Link to="/situacoes" className="text-primary hover:underline">
            Gerenciar situações
          </Link>
        </p>
      </div>

      <Card>
        {carregando ? (
          <p className="text-gray-500 text-center py-8">Carregando...</p>
        ) : (
          <form onSubmit={handleSalvar} className="space-y-4">
            <FormSelect
              label="Situação em andamento (aplicada ao assumir)"
              value={emAndamento}
              onChange={(e) => setEmAndamento(e.target.value)}
              options={opcoes(abertas)}
            />
            <FormSelect
              label="Situação disponível (aplicada ao devolver e ao criar)"
              value={disponivel}
              onChange={(e) => setDisponivel(e.target.value)}
              options={opcoes(abertas)}
            />
            <FormSelect
              label="Situação de conclusão (deve encerrar a tarefa)"
              value={conclusao}
              onChange={(e) => setConclusao(e.target.value)}
              options={opcoes(encerradas)}
            />
            <Button type="submit" isLoading={salvando}>
              Salvar
            </Button>
          </form>
        )}
      </Card>
    </div>
  );
}
