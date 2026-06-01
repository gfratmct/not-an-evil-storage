import { lazy } from 'solid-js';
import { Router, Route } from '@solidjs/router';
import { MainLayout } from '~/components/templates/MainLayout';

const Dashboard = lazy(() => import('~/pages/Dashboard').then((m) => ({ default: m.Dashboard })));
const Files     = lazy(() => import('~/pages/Files').then((m) => ({ default: m.Files })));
const FileDetail = lazy(() => import('~/pages/FileDetail').then((m) => ({ default: m.FileDetail })));
const Search    = lazy(() => import('~/pages/Search').then((m) => ({ default: m.Search })));
const Ask       = lazy(() => import('~/pages/Ask').then((m) => ({ default: m.Ask })));

function Layout(props: { children?: any }) {
  return <MainLayout>{props.children}</MainLayout>;
}

export const App = () => (
  <Router root={Layout}>
    <Route path="/" component={Dashboard} />
    <Route path="/files" component={Files} />
    <Route path="/files/:id" component={FileDetail} />
    <Route path="/search" component={Search} />
    <Route path="/ask" component={Ask} />
  </Router>
);
