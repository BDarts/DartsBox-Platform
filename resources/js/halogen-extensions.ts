// Registers the application's components and pages with the panel, which loads the built module with
// AssetModules.
import { registerHalogenPage } from '@halogenhq/core/registry';

registerHalogenPage('Organizations', () => import('./halogen/pages/organizations'));
registerHalogenPage('Account', () => import('./halogen/pages/account'));
