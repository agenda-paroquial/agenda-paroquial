import React from 'react';
import { Church, MapPin, Phone, Mail, Instagram, Facebook } from 'lucide-react';

export const Footer: React.FC = () => {
  return (
    <footer className="bg-slate-900 text-slate-400 border-t border-slate-800 mt-20">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
          <div>
            <div className="flex items-center gap-2 text-white font-bold text-lg mb-3">
              <Church className="w-5 h-5 text-gold-500" />
              Paróquia São José Operário
            </div>
            <p className="text-sm text-slate-400 mb-4 leading-relaxed">
              Comunidade de comunidades unidas pela fé, eucaristia e serviço aos irmãos.
              Arquidiocese de São Paulo.
            </p>
            <div className="flex items-center gap-3">
              <a
                href="https://instagram.com/paroquia.saojose"
                target="_blank"
                rel="noreferrer"
                className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-gold-600 hover:text-slate-950 flex items-center justify-center transition text-slate-300"
              >
                <Instagram className="w-4 h-4" />
              </a>
              <a
                href="https://facebook.com/paroquia.saojose"
                target="_blank"
                rel="noreferrer"
                className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-gold-600 hover:text-slate-950 flex items-center justify-center transition text-slate-300"
              >
                <Facebook className="w-4 h-4" />
              </a>
            </div>
          </div>

          <div>
            <h4 className="text-white font-semibold text-sm uppercase tracking-wider mb-3">
              Igrejas e Comunidades
            </h4>
            <ul className="space-y-2 text-sm">
              <li>
                <span className="font-medium text-slate-300">Igreja Matriz São José</span>
                <span className="block text-xs text-slate-500">Praça da Matriz, 100 - Centro</span>
              </li>
              <li>
                <span className="font-medium text-slate-300">Comunidade N. Sra. das Graças</span>
                <span className="block text-xs text-slate-500">Rua das Palmeiras, 350 - Jardim Esperança</span>
              </li>
              <li>
                <span className="font-medium text-slate-300">Comunidade São Francisco de Assis</span>
                <span className="block text-xs text-slate-500">Av. dos Girassóis, 780 - Vila Nova</span>
              </li>
            </ul>
          </div>

          <div>
            <h4 className="text-white font-semibold text-sm uppercase tracking-wider mb-3">
              Secretaria Paroquial
            </h4>
            <ul className="space-y-2 text-sm">
              <li className="flex items-center gap-2">
                <Phone className="w-4 h-4 text-gold-500 shrink-0" />
                <span>(11) 3322-1100</span>
              </li>
              <li className="flex items-center gap-2">
                <Mail className="w-4 h-4 text-gold-500 shrink-0" />
                <span>contato@paroquiasaojose.org.br</span>
              </li>
              <li className="flex items-start gap-2">
                <MapPin className="w-4 h-4 text-gold-500 shrink-0 mt-0.5" />
                <span>Atendimento: Terça a Sábado das 08h às 17h</span>
              </li>
            </ul>
          </div>
        </div>

        <div className="border-t border-slate-800 mt-8 pt-6 text-center text-xs text-slate-500">
          <p>© {new Date().getFullYear()} Paróquia São José Operário. Sistema de Gestão e Agenda Paroquial.</p>
        </div>
      </div>
    </footer>
  );
};

