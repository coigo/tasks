import { Outlet, Link, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import {
  LayoutDashboard,
  ListTodo,
  LayoutGrid,
  FolderKanban,
  ListOrdered,
  FileBarChart,
  LogOut,
  Menu,
  X,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import api from '../services/api';
import { NotificationBell } from './NotificationBell';

export function Layout() {
  const { logout } = useAuth();
  const location = useLocation();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [primeiroNome, setPrimeiroNome] = useState('');

  useEffect(() => {
    const controller = new AbortController();

    api.get<{ nome: string }>('/usuarios/eu', { signal: controller.signal })
      .then(({ data }) => setPrimeiroNome(data.nome.trim().split(/\s+/, 1)[0]))
      .catch(() => undefined);

    return () => controller.abort();
  }, []);

  const menuItems = [
    { path: '/', label: 'Início', icon: LayoutDashboard },
    { path: '/fila', label: 'Fila', icon: ListOrdered },
    { path: '/tarefas', label: 'Tarefas', icon: ListTodo },
    { path: '/projetos', label: 'Projetos', icon: FolderKanban },
    { path: '/cadastros', label: 'Cadastros', icon: LayoutGrid },
    { path: '/relatorios', label: 'Relatórios', icon: FileBarChart },
  ];

  const rotasCadastros = ['/cadastros', '/situacoes', '/tipos', '/usuarios'];

  const isActive = (path: string) => {
    if (path === '/') return location.pathname === '/';
    if (path === '/cadastros') {
      return rotasCadastros.some((rota) => location.pathname.startsWith(rota));
    }
    return location.pathname.startsWith(path);
  };

  return (
    <div className="min-h-screen flex flex-col">
      <header className="bg-white border-b border-gray-200 h-12 flex items-center justify-between px-4 lg:px-5 sticky top-0 z-20">
        <div className="flex shrink-0 items-center gap-3">
          <button
            onClick={() => setSidebarOpen(!sidebarOpen)}
            className="lg:hidden p-1.5 hover:bg-gray-100 rounded-md"
          >
            {sidebarOpen ? <X size={20} /> : <Menu size={20} />}
          </button>
          <h1 className="text-sm font-semibold text-gray-900">Task Manager</h1>
        </div>
        <div className="flex min-w-0 items-center gap-1">
          {primeiroNome && (
            <span className="truncate px-2 text-sm font-medium text-gray-700" title={primeiroNome}>
              {primeiroNome}
            </span>
          )}
          <NotificationBell />
          <button
            onClick={logout}
            className="flex items-center gap-2 px-2.5 py-1.5 text-sm text-gray-600 hover:bg-gray-100 rounded-md"
          >
            <LogOut size={16} />
            <span className="hidden sm:inline">Sair</span>
          </button>
        </div>
      </header>

      <div className="flex flex-1">
        <aside
          className={`${
            sidebarOpen ? 'translate-x-0' : '-translate-x-full'
          } lg:translate-x-0 fixed lg:static inset-y-0 left-0 z-10 w-56 bg-white border-r border-gray-200 transition-transform duration-200 pt-12 lg:pt-0`}
        >
          <nav className="p-3 space-y-0.5">
            {menuItems.map((item) => (
              <Link
                key={item.path}
                to={item.path}
                onClick={() => setSidebarOpen(false)}
                className={`relative flex items-center gap-2.5 px-3 py-1.5 text-sm rounded-md transition-colors ${
                  isActive(item.path)
                    ? 'bg-primary/15 text-primary-dark font-medium before:absolute before:left-0 before:top-1.5 before:bottom-1.5 before:w-0.5 before:rounded-full before:bg-primary'
                    : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900'
                }`}
              >
                <item.icon size={16} />
                <span>{item.label}</span>
              </Link>
            ))}
          </nav>
        </aside>

        {sidebarOpen && (
          <div
            className="fixed inset-0 bg-black/20 z-0 lg:hidden"
            onClick={() => setSidebarOpen(false)}
          />
        )}

        <main className="flex-1 p-4 lg:p-5 overflow-auto">
          <div className="max-w-7xl mx-auto">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
