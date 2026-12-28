/**
 * Creating a sidebar enables you to:
 - create an ordered group of docs
 - render a sidebar for each doc of that group
 - provide next/previous navigation

 The sidebars can be generated from the filesystem, or explicitly defined here.

 Create as many sidebars as you'd like.
 */

// @ts-check

/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  // By default, Docusaurus generates a sidebar from the docs folder structure
  tutorialSidebar: [
    {
      type: 'doc',
      id: 'intro',
      label: 'Introduction',
    },
    {
      type: 'doc',
      id: 'installation',
      label: 'Installation',
    },
    {
      type: 'category',
      label: 'Authentication & Configuration',
      items: [
        'authentication',
        'configuration',
      ],
    },
    {
      type: 'doc',
      id: 'resources',
      label: 'Resources',
    },
    {
      type: 'category',
      label: 'Management',
      items: [
        'resources/management',
        'resources/management/project',
      ],
    },
    {
      type: 'category',
      label: 'Storage',
      items: [
        'resources/storage',
        'resources/storage/blockstorage',
        'resources/storage/snapshot',
        'resources/storage/backup',
        'resources/storage/restore',
      ],
    },
    {
      type: 'category',
      label: 'Network',
      items: [
        'resources/network',
        {
          type: 'doc',
          id: 'resources/network/vpc',
          label: 'VPC Network (Virtual Private Cloud Network)',
        },
        'resources/network/subnet',
        'resources/network/router',
        'resources/network/internetgateway',
        'resources/network/networkinterface',
        'resources/network/securitygroup',
        'resources/network/securityrule',
        'resources/network/elasticip',
        'resources/network/loadbalancer',
        'resources/network/vpcpeering',
        'resources/network/vpntunnel',
        'resources/network/vpnroute',
      ],
    },
    {
      type: 'category',
      label: 'Database',
      items: [
        'resources/database',
        'resources/database/dbaas',
        'resources/database/dbaas.database',
        'resources/database/dbaas.user',
        'resources/database/backup',
      ],
    },
    {
      type: 'category',
      label: 'Schedule',
      items: [
        'resources/schedule',
        'resources/schedule/job',
      ],
    },
    {
      type: 'category',
      label: 'Security',
      items: [
        'resources/security',
        'resources/security/kms',
        'resources/security/key',
        'resources/security/kmip',
      ],
    },
    {
      type: 'category',
      label: 'Compute',
      items: [
        'resources/compute',
        'resources/compute/cloudserver',
        'resources/compute/keypair',
      ],
    },
    {
      type: 'category',
      label: 'Container',
      items: [
        'resources/container',
        'resources/container/kaas',
        'resources/container/containerregistry',
      ],
    },
    {
      type: 'category',
      label: 'Use Cases',
      items: [
        'examples',
        'examples/basic-usage',
        'examples/cloudserver',
        'examples/kubernetes',
        'examples/database',
        'examples/containerregistry',
      ],
    },
  ],
};

module.exports = sidebars;
