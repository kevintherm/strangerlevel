import { api } from './api';

/** What the dashboard's pages share: the reports nobody checked yet, for the menu's badge. */
class Admin {
  open = $state(0);

  countReports = () =>
    api
      .reports(false)
      .then((r) => (this.open = r.reports.length))
      .catch(() => {});
}

export const admin = new Admin();
