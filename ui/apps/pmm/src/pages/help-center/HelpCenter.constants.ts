import { PMM_NEW_NAV_GRAFANA_PATH } from 'lib/constants';
import { HelpCard } from './help-center-card/HelpCenterCard.types';

export const CARD_IDS = {
  pmmDocs: 'pmm-docs',
  support: 'support',
  pmmDump: 'pmm-dump',
  pmmLogs: 'pmm-logs',
  sourceCode: 'source-code',
  tips: 'tips',
};

export const START_ICON = {
  download: 'download',
  map: 'map',
};

export const getCardData = ({
  startProductTour,
}: {
  startProductTour: () => void;
}): HelpCard[] => [
  {
    id: CARD_IDS.pmmDocs,
    title: 'Postgres1st WatchTower documentation',
    description:
      'From setup to troubleshooting, you’ll find step-by-step instructions, tips, and best practices to get the most out of Postgres1st WatchTower.',
    buttons: [
      {
        text: 'View docs',
        target: '_blank',
        url: 'https://docs.postgresfirst.com/',
      },
    ],
    adminOnly: false,
    accented: true,
  },
  {
    id: CARD_IDS.support,
    title: 'Postgres1st support',
    description:
      'From 24/7 technical support to fully managed services, Postgres1st’s trusted experts are ready to help you optimize, troubleshoot, and scale.',
    buttons: [
      {
        text: 'Contact support',
        target: '_blank',
        url: 'https://postgresfirst.com/support',
      },
    ],
    adminOnly: false,
    accented: true,
  },
  {
    id: CARD_IDS.pmmDump,
    title: 'Postgres1st WatchTower dump',
    description:
      'Generate datasets to securely share your data with Postgres1st Support. This helps our experts quickly diagnose and replicate issues.',
    buttons: [
      {
        text: 'Manage datasets',
        to: `${PMM_NEW_NAV_GRAFANA_PATH}/pmm-dump`,
      },
    ],
    adminOnly: true,
    accented: true,
  },
  {
    id: CARD_IDS.pmmLogs,
    title: 'Postgres1st WatchTower logs',
    description:
      'Download your Postgres1st WatchTower logs as a ZIP file for easy sharing and faster issue diagnosis.',
    buttons: [
      {
        text: 'Export logs',
        target: '_blank',
        url: '/logs.zip',
        startIconName: START_ICON.download,
      },
    ],
    adminOnly: true,
  },
  {
    id: CARD_IDS.sourceCode,
    title: 'Source code and licences',
    description:
      'Postgres1st WatchTower is free software under the GNU Affero General Public License, version 3. Read the notice for the licences and the upstream attribution, and where to get the source code.',
    buttons: [
      {
        text: 'View notice and source',
        target: '_blank',
        url: 'https://github.com/postgres1st/PGFWatchtower/blob/main/NOTICE',
      },
    ],
    adminOnly: false,
  },
  {
    id: CARD_IDS.tips,
    title: 'Useful tips',
    description:
      'Need a refresher? Start the onboarding tour again for useful tips.',
    adminOnly: false,
    buttons: [
      {
        text: 'Start Postgres1st WatchTower tour',
        startIconName: START_ICON.map,
        dataTestId: 'tips-card-start-product-tour-button',
        onClick: startProductTour,
      },
    ],
  },
];
