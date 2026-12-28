export const firewallRules = (server, apiPort) => [
  ['1', 'Outgoing', 'Allow', server, `TCP 21115-21117, UDP 21116, TCP ${apiPort}`],
  ['2', 'Outgoing', 'Block', 'Every other address', 'TCP 21115-21119, UDP 21116'],
  ['3', 'Incoming', 'Block', 'Every address', 'All ports, with no port forwarding'],
]

export const helpTopics = (server, apiPort) => [
  {
    id: 'support', title: 'Help a customer now', body: [
      { steps: [
        'Ask the customer to open Sarvdesk. It shows their ID and a one-time password.',
        'Open Sarvdesk Technician, enter the ID, and connect.',
        'Enter the one-time password they read to you.',
        'Ask them to click Accept. The session starts only after both.',
      ] },
      { p: 'Ask for the password only in a call that you or the customer started on purpose. Nobody from your team should ever ask for it in an unexpected call or message.' },
    ],
  },
  {
    id: 'unattended', title: 'Computers with nobody there', body: [
      { steps: [
        'Get the customer\'s written permission.',
        'Set a different long, random password on each computer, and keep it in a password manager.',
        'Add the computer to that customer\'s address book here, without the password.',
        'Check Activity > Connections regularly.',
        'Uninstall it when the work with that customer ends.',
      ] },
    ],
  },
  {
    id: 'firewall', title: 'Customer firewall rules', body: [
      { p: 'Most networks need no change, because Sarvdesk only connects outward. A business that filters its traffic can use these rules on its edge firewall, in this order.' },
      { head: ['Order', 'Direction', 'Action', 'To or from', 'Ports'], rows: firewallRules(server, apiPort) },
      { p: `Rule 1 lets Sarvdesk reach your server. Rule 2 stops standard RustDesk from reaching other servers on its usual ports. Do not block TCP 443 to other addresses, because normal websites use it.` },
      { p: 'If your server gets a new IP address, every customer who uses these rules has to update rule 1.' },
      { p: 'The rules do not check who is connecting, they do not cover laptops outside that network, and they do not stop other remote-control tools.' },
    ],
  },
  {
    id: 'server', title: 'Ports on your server', body: [
      { head: ['Port', 'Used for', 'Who needs it'], rows: [
        ['TCP 21115', 'Connection test', 'Customers and technicians'],
        ['TCP and UDP 21116', 'Finding computers by ID', 'Customers and technicians'],
        ['TCP 21117', 'Relay for remote sessions', 'Customers and technicians'],
        [`TCP ${apiPort}`, 'Sign-in and this panel', 'Technicians and admins'],
        ['TCP 22', 'Server maintenance (SSH)', 'Only your own address'],
      ] },
    ],
  },
  {
    id: 'people', title: 'Technicians and access', body: [
      { p: 'Give each technician their own account under People > Users, and keep admin rights for as few people as possible. Customers do not need an account.' },
      { qa: [
        ['A technician leaves the team', 'Disable the account under Users, delete their entries under Active sign-ins, and change the passwords of the unattended computers they knew.'],
        ['What is the difference between teams?', 'In a shared team, members see each other\'s computers. In a standard team, only admins see them.'],
        ['Does this panel decide who can connect?', 'No. It organises computers and people. A computer lets someone in when they have its ID and password, and in the Support app also when the customer clicks Accept.'],
      ] },
    ],
  },
  {
    id: 'two-factor', title: 'Two-factor sign-in', body: [
      { qa: [
        ['How is it set up?', 'At the first sign-in, scan the QR code with an authenticator app and save the recovery codes. Technicians do this once here in the panel before they sign in to the app.'],
        ['I have a new phone', 'With the old phone at hand, open My details and choose Move to a new phone.'],
        ['I lost my phone', 'Sign in with a recovery code, then choose Move to a new phone and use another recovery code.'],
        ['A technician lost their phone and codes', 'Make sure it is really them, then choose Reset 2FA next to their name under Users.'],
        ['The only admin lost both', 'On the server, run: cd /docker/sarvdesk && docker compose exec api ./apimain reset-2fa admin'],
        ['The code is always refused', 'Turn on automatic time on the phone, and check the clock of the server. Each code also works only once.'],
      ] },
    ],
  },
  {
    id: 'problems', title: 'When a connection fails', body: [
      { qa: [
        ['Sarvdesk does not say Ready', `The computer cannot reach ${server}. Check its internet connection, then the firewall rules above.`],
        ['The ID is offline', 'Sarvdesk is closed, the computer is asleep, or it lost its connection.'],
        ['Key mismatch', 'The app was made for another server. Download it again from your own page.'],
        ['Wrong password', 'The one-time password changes. Ask the customer to read the one on their screen now.'],
        ['The session is slow', 'Lower the image quality in the session\'s display menu, and check the upload speed at both ends.'],
        ['Too many failed attempts', 'The address is blocked for 30 minutes. Wait, or restart the service on the server.'],
      ] },
    ],
  },
  {
    id: 'care', title: 'Looking after the server', body: [
      { steps: [
        'Keep a copy of /docker/sarvdesk/data in another place. It holds the accounts and the server key.',
        'Never share data/server/id_ed25519. If it is lost, every installed app has to be replaced.',
        'Try updates on the lab server before the live one.',
      ] },
    ],
  },
]
