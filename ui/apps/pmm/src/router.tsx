import React from 'react';
import { Navigate, createBrowserRouter } from 'react-router-dom';
import { Settings } from 'pages/settings';
import { Updates } from 'pages/updates';
import { UpdateClients } from 'pages/update-clients/UpdateClients';
import { MainWithNav } from 'components/main/MainWithNav';
import { NotFoundPage } from 'pages/not-found';
import { HelpCenter } from 'pages/help-center';
import Providers from 'Providers';
import { PMM_NEW_NAV_PATH, UPDATES_ENABLED } from 'lib/constants';
import {
  EditServiceRedirect,
  InventoryRedirect,
  Redirect,
  SettingsRedirect,
  advisorsRedirects,
} from 'components/redirect';
import {
  Agents,
  EditService,
  Inventory,
  Nodes,
  Services,
} from 'pages/inventory';
import { PersistedFilters } from 'components/persisted-filters';
import { AdvisorsList } from 'pages/advisors';
import { CHECK_FILTER_PARAMS } from 'pages/advisors/AdvisorsList.constants';
import { AdvisorInsights } from 'pages/advisors/insights';
import { INSIGHT_FILTER_PARAMS } from 'pages/advisors/insights/AdvisorInsights.filters';
import { AdvisorRuns } from 'pages/advisors/runs';
import { RUN_FILTER_PARAMS } from 'pages/advisors/runs/AdvisorRuns.filters';
import { AdvisorScheduler } from 'pages/advisors/scheduler';
import { AlertsPage } from 'pages/alerting/status';

const router = createBrowserRouter(
  [
    {
      path: '',
      element: <Providers />,
      children: [
        {
          path: PMM_NEW_NAV_PATH,
          element: <MainWithNav />,
          children: [
            {
              path: '',
              element: <Navigate to="graph" />,
            },
            ...(UPDATES_ENABLED
              ? [
                  {
                    path: 'updates',
                    element: <Updates />,
                  },
                  {
                    path: 'updates/clients',
                    element: <UpdateClients />,
                  },
                ]
              : []),
            {
              path: 'help',
              element: <HelpCenter />,
            },
            {
              path: 'alerting',
              children: [
                {
                  path: 'status',
                  element: <AlertsPage />,
                },
              ],
            },
            {
              path: 'settings/:tab?',
              element: <Settings />,
            },
            {
              path: 'inventory',
              children: [
                {
                  path: '',
                  element: <Navigate to="services" replace />,
                },
                {
                  element: <Inventory />,
                  children: [
                    {
                      path: 'services',
                      element: <Services />,
                    },
                    {
                      path: 'nodes',
                      element: <Nodes />,
                    },
                  ],
                },
                {
                  path: 'services/:serviceId/agents',
                  element: <Agents />,
                },
                {
                  path: 'services/:serviceId/edit',
                  element: <EditService />,
                },
                {
                  path: 'nodes/:nodeId/agents',
                  element: <Agents />,
                },
              ],
            },
            // Fallback
            {
              path: 'advisors',
              children: [
                {
                  path: '',
                  element: (
                    <PersistedFilters
                      storageKey="pfw-ui.advisors.catalog.filters"
                      params={CHECK_FILTER_PARAMS}
                    >
                      <AdvisorsList />
                    </PersistedFilters>
                  ),
                },
                {
                  path: 'insights',
                  element: (
                    <PersistedFilters
                      storageKey="pfw-ui.advisors.insights.filters"
                      params={INSIGHT_FILTER_PARAMS}
                    >
                      <AdvisorInsights />
                    </PersistedFilters>
                  ),
                },
                {
                  path: 'runs',
                  element: (
                    <PersistedFilters
                      storageKey="pfw-ui.advisors.runs.filters"
                      params={RUN_FILTER_PARAMS}
                    >
                      <AdvisorRuns />
                    </PersistedFilters>
                  ),
                },
                {
                  path: 'scheduler',
                  element: <AdvisorScheduler />,
                },
              ],
            },
            {
              path: 'graph/settings/:tab?',
              element: <SettingsRedirect />,
            },
            {
              path: 'graph/alerting/alerts',
              element: <Navigate to="/alerting/status" replace />,
            },
            {
              path: 'graph/inventory/*',
              element: <InventoryRedirect />,
            },
            {
              path: 'graph/edit-instance/:serviceId',
              element: <EditServiceRedirect />,
            },
            {
              path: 'edit-instance/:serviceId',
              element: <EditServiceRedirect />,
            },
            ...advisorsRedirects,
            // Grafana routes are handled at the Main component level
            {
              path: 'graph/*',
              element: <React.Fragment />,
            },
            {
              path: '*',
              element: <NotFoundPage />,
            },
          ],
        },
        // Provide fallback for /next/* paths to redirect to the root path
        {
          path: '/next/*',
          element: <Redirect />,
        },
      ],
    },
  ],
  {
    basename: '/pfw-ui',
  }
);

export default router;
