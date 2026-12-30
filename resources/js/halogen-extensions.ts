// Registers the application's components and pages with the panel, which loads the built module with
// AssetModules.
import { registerHalogenPage } from '@halogenhq/core/registry';

registerHalogenPage('Organizations', () => import('./halogen/pages/organizations'));
registerHalogenPage('ApplicationReviews', () => import('./halogen/pages/application-reviews'));
registerHalogenPage('Account', () => import('./halogen/pages/account'));
