export const Messages = {
  title: (version?: string) =>
    version
      ? `Postgres1st WatchTower Server was updated to ${version}`
      : 'Postgres1st WatchTower Server was updated',
  description:
    ': this page is still running the previous version. Reload to finish.',
  reload: 'Reload now',
  dismiss: 'Not now',
};
