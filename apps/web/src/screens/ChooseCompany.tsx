/**
 * Elegir empresa (`PUT /v1/auth/session/company`): para quien trabaja en varias empresas (ADR-0026 §3). También sirve
 * para cambiar de empresa.
 *
 * Cómo funciona: la API emite una sesión nueva con esa empresa (otro token, en la cookie) y cierra la anterior. La
 * pantalla guarda la sesión nueva y va a la raíz, que la lleva a su sucursal.
 *
 * @packageDocumentation
 */

import { Button } from '@umami/ui';
import { useMutation } from '@tanstack/react-query';
import { useNavigate, useRouteContext } from '@tanstack/react-router';

import { useLogout } from '../logout';
import { sessionKey } from '../session';
import { CenteredPage } from './common';

/** La pantalla para elegir empresa. */
export function ChooseCompany() {
  // `session` lo agregó la guarda de esta ruta a su contexto.
  const { api, queryClient, session } = useRouteContext({ from: '/empresa' });
  const navigate = useNavigate();
  const logout = useLogout();

  const choose = useMutation({
    mutationFn: async (companyId: string) => {
      const { data } = await api.PUT('/v1/auth/session/company', {
        body: { company_id: companyId },
      });
      if (data === undefined) {
        throw new Error('No se pudo elegir la empresa');
      }
      return data;
    },
    onSuccess: async (next) => {
      // Las consultas de la empresa anterior ya no sirven: se olvidan antes de guardar la sesión nueva.
      queryClient.clear();
      queryClient.setQueryData(sessionKey, next);
      await navigate({ to: '/' });
    },
  });

  return (
    <CenteredPage title="¿En qué empresa vas a trabajar?">
      <p className="text-ink-secondary">
        Hola, {session.user.name}. Trabajas en más de una empresa.
      </p>
      <ul className="grid gap-2">
        {session.companies.map((company) => (
          <li key={company.id}>
            <Button
              variant={company.id === session.company?.id ? 'primary' : 'secondary'}
              className="w-full justify-start"
              isPending={choose.isPending && choose.variables === company.id}
              isDisabled={choose.isPending}
              onPress={() => {
                choose.mutate(company.id);
              }}
            >
              {company.name}
            </Button>
          </li>
        ))}
      </ul>
      {choose.isError ? (
        <p role="alert" className="text-error-text">
          No pudimos abrir esa empresa. Inténtalo otra vez.
        </p>
      ) : null}
      <Button
        variant="ghost"
        onPress={() => {
          logout.mutate();
        }}
      >
        Salir
      </Button>
    </CenteredPage>
  );
}
