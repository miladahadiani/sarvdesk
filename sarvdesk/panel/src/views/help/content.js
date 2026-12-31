export const firewallRules = [
  ['1', 'Outgoing', 'Allow', '{server}', 'TCP 21115-21117, UDP 21116, TCP {port}'],
  ['2', 'Outgoing', 'Block', 'Every other address', 'TCP 21115-21119, UDP 21116'],
  ['3', 'Incoming', 'Block', 'Every address', 'All ports, with no port forwarding'],
]

const mikrotik = `/ip firewall address-list
add list=sarvdesk address={server} comment="Sarvdesk server"

/ip firewall filter
add chain=forward action=accept protocol=tcp dst-address-list=sarvdesk dst-port=21115-21117,{port} comment="Sarvdesk 1: allow TCP"
add chain=forward action=accept protocol=udp dst-address-list=sarvdesk dst-port=21116 comment="Sarvdesk 2: allow UDP"
add chain=forward action=drop protocol=tcp dst-port=21115-21119 out-interface-list=WAN comment="Sarvdesk 3: block other servers, TCP"
add chain=forward action=drop protocol=udp dst-port=21116 out-interface-list=WAN comment="Sarvdesk 4: block other servers, UDP"

/ipv6 firewall filter
add chain=forward action=drop protocol=tcp dst-port=21115-21119 out-interface-list=WAN comment="Sarvdesk 5: block other servers, IPv6 TCP"
add chain=forward action=drop protocol=udp dst-port=21116 out-interface-list=WAN comment="Sarvdesk 6: block other servers, IPv6 UDP"`

const installScript = String.raw`@echo off
set SRC=\\SERVER\Deploy$\SarvdeskUnattended-1.5.5.exe
set APP=%ProgramFiles%\SarvdeskUnattended\SarvdeskUnattended.exe
if exist "%APP%" exit /b 0
copy /y "%SRC%" "%SystemRoot%\Temp\SarvdeskSetup.exe" || exit /b 1
"%SystemRoot%\Temp\SarvdeskSetup.exe" --silent-install
for /l %%i in (1,1,24) do (
  if exist "%APP%" exit /b 0
  ping -n 6 127.0.0.1 >nul
)
exit /b 1`

const makeCertificate = String.raw`$cert = New-SelfSignedCertificate -Type CodeSigningCert -Subject "CN=Sarvsepid Company" -KeyAlgorithm RSA -KeyLength 3072 -HashAlgorithm SHA256 -NotAfter (Get-Date).AddYears(5) -CertStoreLocation Cert:\CurrentUser\My
Export-Certificate -Cert $cert -FilePath .\sarvsepid.cer
Export-PfxCertificate -Cert $cert -FilePath .\sarvsepid-private.pfx -Password (Read-Host -AsSecureString "New password for the backup")`

const signApps = String.raw`$cert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Where-Object Subject -eq "CN=Sarvsepid Company" | Sort-Object NotAfter | Select-Object -Last 1
Get-ChildItem .\Sarvdesk*.exe | ForEach-Object { Set-AuthenticodeSignature $_.FullName -Certificate $cert -HashAlgorithm SHA256 -TimestampServer http://timestamp.digicert.com }`

export const forTechnicians = ['overview', 'map', 'support', 'requests', 'books', 'unattended', 'deploy', 'apps', 'first-day', 'my-pages', 'account', 'two-factor', 'report', 'firewall', 'mikrotik', 'problems']

export const helpTopics = [
  {
    id: 'pages', title: 'What each page is for', body: [
      { head: ['Part of the menu', 'Use it to'], rows: [
        ['Overview', 'See what is online and what happened lately'],
        ['Map', 'See where the online computers are'],
        ['Messages', 'Answer help requests from the app and messages from the download page'],
        ['Alerts', 'See everything the server warned you about'],
        ['Apps', 'Copy the customers\' download link, and publish new versions'],
        ['Computers', 'Find and group computers, decide which can be reached, and keep address books'],
        ['People', 'Manage technicians, teams and active sign-ins'],
        ['Activity', 'See who connected where, file transfers and sign-ins'],
        ['Server', 'See how the server is doing, and set up email alerts and backups'],
        ['My account', 'Change your own password, phone and address book'],
      ] },
    ],
  },
  {
    id: 'overview', title: 'Overview', words: 'home dashboard server details key خانه داشبورد accueil', body: [
      { p: 'The first page gives a quick picture and refreshes every 30 seconds.' },
      { head: ['Part of the page', 'What it shows'], rows: [
        ['Online now', 'Computers that reported to the server in the last minute'],
        ['Recent connections', 'The last six sessions. Show all opens the full list.'],
        ['Server details', 'Only for admins: the addresses and public key of your server. The Sarvdesk apps have them built in, so normally nobody has to type them.'],
      ] },
    ],
  },
  {
    id: 'map', title: 'The map of online computers', words: 'location city country place geo network نقشه مکان شهر carte lieu ville', body: [
      { p: 'Map shows the computers that are online now, and refreshes every 30 seconds. The number in a dot is how many there are. An admin sees all of them, and a technician those of their own groups.' },
      { steps: [
        'Click a dot or a place in the list to see its computers, with their group and ID.',
        'Choose a customer group to see only that one.',
        'Zoom with the mouse wheel or + and −, and drag the map to move it. My customers goes back to where most computers are.',
      ] },
      { qa: [
        ['Why is a computer in the wrong city?', 'The place is a guess from the internet address, and many providers use addresses of another city, often Tehran. It is never an exact location. A VPN shows the place of the VPN.'],
        ['How do I correct it?', 'Choose the customer group on the map, then Set the place of this group. Click on the map, write the name and save. All computers of that group are shown there from then on. Only admins can do this.'],
        ['What does Place not known mean?', 'The address is a local one, uses IPv6, or is not in the list of places. Such computers are only in the list on the side.'],
        ['Can I see my technicians on the map?', 'Yes, as an admin. The blue squares are people who have Sarvdesk Technician or this panel open now, and the list on the side has their names. Click a name to go there, or turn them off with the switch. Technicians do not see each other.'],
        ['Why is a technician not there?', 'They are signed out, or have closed the app for more than about two minutes. Apps from before this feature only show up for a moment when they are opened. Tell your team that admins see their approximate city.'],
        ['Does anybody else learn where my customers are?', 'No. The list of places is on your own server, and no address is sent anywhere.'],
      ] },
    ],
  },
  {
    id: 'start', title: 'Set up a new server, in order', body: [
      { steps: [
        'Sign in, set up your authenticator app, and store the recovery codes in a safe place.',
        'Open the menu with your name in the top corner and choose Change password.',
        'Set up Email alerts and send a test.',
        'Make a backup key under Backup, and turn on scheduled backups.',
        'Add a computer group for each customer, then a user for each technician with the groups they need.',
        'Upload the three apps under Apps, and open the download link once yourself.',
        'Help one test computer from start to finish before you give the link to customers.',
        'Decide under Customer access whether to use the list of networks or only approved computers.',
      ] },
    ],
  },
  {
    id: 'computers-menu', title: 'The pages under Computers, and how they work together', words: 'group tag address book new customer add مشتری جدید nouveau client', body: [
      { head: ['Page', 'What it is for'], rows: [
        ['All computers', 'Every computer that has opened Sarvdesk. Search, block, group or save it here.'],
        ['Computer groups', 'Decides which technician can connect. Make one group for each customer.'],
        ['Customer access', 'Decides which customer computers can be reached at all.'],
        ['Address books', 'Named contact lists that you can share with a person or a team.'],
        ['Address book entries', 'The computers saved in those books, with a name, a phone number and a note.'],
        ['Tags', 'Colored labels that make a long list easier to sort.'],
      ] },
      { p: 'To add a new customer from start to finish:' },
      { steps: [
        'Under Computer groups, add a group with the customer\'s name.',
        'When their computers appear under All computers, select them and choose Put the selected in a group.',
        'Under Users, edit each technician who helps this customer, and add the group.',
        'Under Customer access, add the WAN address of their office.',
        'If it helps your team, save the computers in a shared address book with the contact person.',
      ] },
      { qa: [
        ['What is the difference between a group and an address book?', 'A group gives permission to connect. An address book only helps to find a computer, so a technician can see it there and still be refused.'],
        ['What is the difference between a group and Customer access?', 'Groups limit your technicians. Customer access limits the customers\' computers.'],
      ] },
    ],
  },
  {
    id: 'all-computers', title: 'All computers: every button', words: 'export import csv excel delete filter search online connect block approve column حذف خروجی اتصال جستجو exporter supprimer', body: [
      { p: 'A computer appears here by itself, soon after Sarvdesk is opened on it. A green dot means that it is online.' },
      { head: ['Button or column', 'What it does'], rows: [
        ['Search', 'Fill in one or more boxes, such as ID, computer name or IP address, and then search.'],
        ['Connect', 'Opens Sarvdesk Technician with this computer. The app must be installed on the computer you are using.'],
        ['Add to address book', 'Saves it in an address book, with a contact and a note.'],
        ['Edit', 'Changes its group, or gives it an alias, for example the customer and the room.'],
        ['Approve', 'Marks a new computer as known. The button is there only while the computer is not approved.'],
        ['Block', 'Nobody can connect to it, and an open session ends. Unblock reverses this.'],
        ['Delete', 'Removes it from the list. If Sarvdesk is still used there, it comes back without a group. To keep a computer out, block it.'],
        ['Export and Import', 'Export saves the list as a CSV file for Excel. Import adds computers from such a file.'],
        ['Gear button', 'Chooses the columns and their order.'],
      ] },
      { p: 'To change many computers at once, tick them in the first column. Then use Put the selected in a group, Block selected, Add selected to address book or Delete selected.' },
      { qa: [
        ['What do the labels next to an ID mean?', 'Blocked: you blocked it. Not approved: only approved computers is on and this one is new. Network not in the list: the white list is on and its address is not in it.'],
      ] },
    ],
  },
  {
    id: 'support', words: 'poshtibani connect remote پشتیبانی', title: 'Help a customer now', body: [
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
    id: 'requests', words: 'ticket help desk تیکت billet', title: 'Help requests from the app', body: [
      { p: 'Customers can choose Ask for help in Sarvdesk and write what is wrong. The request arrives under Messages with their Sarvdesk ID and phone number, and by email when email alerts are on.' },
      { steps: [
        'Open Messages and choose I\'ll take it. The customer sees that a technician is on it, and your colleagues see that it is yours.',
        'Call the customer at the number in the request, so that they expect you.',
        'Copy the ID and the one-time password from the request into Sarvdesk Technician, and connect. The customer clicks Accept.',
        'Write to the customer under the ticket when a call is not needed. They read it in Sarvdesk and can answer there.',
        'When you are finished, choose Mark as done.',
      ] },
      { qa: [
        ['Who sees which request?', 'A technician sees, takes and answers only the requests from computers in their own groups. Admins see all of them. A new computer has no group yet, so only admins see its requests, and technicians who were given No group assigned.'],
        ['Who sees the messages from the download page?', 'Only admins, because they belong to no computer.'],
        ['How do I keep the phone number of a customer?', 'Choose Add to address book under the message. The name and contact are saved with the computer\'s ID.'],
        ['Why does a request show no password?', 'It is there only while the customer has the Support app open with the ticket, and it goes away about half a minute after they close it. Sarvdesk Unattended never sends its password, and versions from before this feature do not either. Ask for it on the phone then.'],
        ['Is it safe to see the password here?', 'Yes. It is a one-time password that changes after each connection, and nobody gets in until the customer clicks Accept. Only people who may see the request see it. It is not stored, and it is never in an email or a backup.'],
        ['Can I trust the ID in a request?', 'Treat it as a note, not as proof, because anyone can write a request. The call, the password and the Accept click are what protect the customer.'],
        ['I took it by mistake', 'Choose Give it back. The customer sees that the request is waiting again.'],
        ['How fast do I see a new one?', 'Within about 15 seconds while the panel is open in a browser tab.'],
        ['What is the number for?', 'Each request is a ticket with its own number, which the customer sees too. Use it when you talk about it.'],
        ['The customer has the same problem again', 'They can write in the closed ticket, under Earlier tickets in the app. That opens it again, with everything written before.'],
      ] },
    ],
  },
  {
    id: 'books', title: 'Address books, contacts and tags', body: [
      { p: 'An address book is a technician\'s list of computers, with a name, a contact and a note for each. It appears in this panel and in Sarvdesk Technician.' },
      { steps: [
        'Under Address books, choose Add, and give the book a name and an owner.',
        'Open Sharing rules and add a rule: Read, Read and write, or Full control, for a user or a team.',
        'Under Address book entries, add the computers with their ID, alias, contact and note. You can also add them from All computers or from a message.',
        'Under Tags, create a label with a color, and then choose it in the entry.',
      ] },
      { qa: [
        ['How do I share a book with my team?', 'Under Address books, create a book, open its sharing rules, and choose a person or a team and whether they can only read or also change it.'],
        ['Should I save passwords in it?', 'No. Keep them in a password manager.'],
        ['What are tags for?', 'They mark computers with a word and a color, for example a customer or a city, so a long list is easier to filter.'],
      ] },
    ],
  },
  {
    id: 'unattended', words: 'server service password bedoone hozoor بدون حضور', title: 'Computers with nobody there', body: [
      { steps: [
        'Get the customer\'s written permission.',
        'Download Sarvdesk Unattended on the Apps page, and copy it to that computer.',
        'Open it there and choose Install, so that it also runs before anyone signs in to Windows.',
        'Choose Set a password. Use a different long, random one on each computer, and keep it in a password manager. Until then nobody can connect.',
        'Connect once from Sarvdesk Technician to try it.',
        'Add the computer to that customer\'s address book here, without the password.',
        'Check Activity > Connections regularly.',
        'Uninstall it when the work with that customer ends.',
      ] },
    ],
  },
  {
    id: 'deploy', title: 'Install on many computers with Active Directory', words: 'ad gpo group policy msi exe silent install deploy domain network script اکتیو دایرکتوری گروپ پالیسی نصب گروهی شبکه دامین déployer stratégie de groupe domaine', body: [
      { p: 'There is no MSI file, and none is needed. A group policy can install Sarvdesk Unattended with a startup script, and copy Sarvdesk (Support), which runs without installing. Try it on one computer first.' },
      { p: 'Sarvdesk Unattended:' },
      { steps: [
        'Put the app in a shared folder. Give Domain Computers read access, and let only administrators change files there.',
        'Save the script below as install-sarvdesk.bat, with your own server, folder and file name.',
        'In Group Policy Management, create a policy for the OU that holds the computers.',
        'Add the script under Computer Configuration > Policies > Windows Settings > Scripts > Startup.',
        'Restart one computer, and check that it appears under All computers.',
        'Set a different password on each computer. Until then nobody can connect to it.',
      ] },
      { code: installScript, copy: 'Copy the script' },
      { p: 'Sarvdesk (Support), in the same kind of policy under Computer Configuration > Preferences > Windows Settings:' },
      { steps: [
        'Under Files, copy the app to C:\\Program Files\\Sarvsepid\\Sarvdesk.exe. Do not name the folder Sarvdesk, or the app believes it is installed.',
        'Under Shortcuts, add a shortcut to it on the desktop of all users.',
      ] },
      { qa: [
        ['Can the script set the password too?', 'No, this is locked on purpose. People in the network could read a password in a script.'],
        ['How do I roll out a new version?', 'Put the new file in the folder and change its name in the script. The line that starts with if exist skips computers that already have the app, so leave that first one out until every computer is updated.'],
        ['The computer does not appear', 'Run gpresult /r /scope computer as administrator there to see whether the policy arrived. Then check that the computer can read the shared folder and reach {server}.'],
        ['Many computers became Not approved', 'Select them under All computers and put them in the customer\'s group. That approves them all at once.'],
      ] },
    ],
  },
  {
    id: 'signing', title: 'Sign the apps for Active Directory customers', words: 'certificate signature code signing publisher unknown trusted gpo self-signed smartscreen امضا گواهی ناشر ناشناس signature certificat éditeur inconnu', body: [
      { p: 'With your own free certificate, Windows shows Sarvsepid Company as the publisher instead of an unknown one. This works only on computers where the certificate is installed, so it is for customers with Active Directory.' },
      { p: 'Once, make the certificate. On your own Windows computer, open PowerShell in an empty folder and run this. It asks for a new password.' },
      { code: makeCertificate, copy: 'Copy the commands' },
      { p: 'For every new version, put the apps in that folder and run this:' },
      { code: signApps, copy: 'Copy the commands' },
      { p: 'At the customer, in Group Policy Management:' },
      { steps: [
        'Create a policy for the OU that holds the computers, or use the one that installs Sarvdesk.',
        'Open Computer Configuration > Policies > Windows Settings > Security Settings > Public Key Policies.',
        'Import sarvsepid.cer under Trusted Root Certification Authorities, and again under Trusted Publishers.',
        'Run gpupdate /force on one computer. In the properties of the app, the Digital Signatures tab must say that the signature is OK.',
      ] },
      { qa: [
        ['Which file must stay secret?', 'sarvsepid-private.pfx. Whoever has it and its password can sign any program in your name, and your customers’ computers would trust it. Keep it offline, and never send it or upload it. Customers get only sarvsepid.cer.'],
        ['PowerShell says UnknownError after signing', 'That is normal while your own computer does not trust the certificate. The file is signed.'],
        ['Does this help customers without Active Directory?', 'No. They still see the warning about an unknown publisher. That needs a certificate from a public company. Do not ask customers to install yours by hand.'],
        ['Is the installed program signed too?', 'No, only the file that you hand out. A rule that allows programs by publisher, such as AppLocker, does not cover the installed one.'],
      ] },
    ],
  },
  {
    id: 'firewall', words: 'port edge fortigate sophos دیوار آتش فایروال پورت', title: 'Customer firewall rules', body: [
      { p: 'Most networks need no change, because Sarvdesk only connects outward. A business that filters its traffic can use these rules on its edge firewall, in this order.' },
      { head: ['Order', 'Direction', 'Action', 'To or from', 'Ports'], rows: firewallRules },
      { p: 'Rule 1 lets Sarvdesk reach your server. Rule 2 stops standard RustDesk from reaching other servers on its usual ports. Do not block TCP 443 to other addresses, because normal websites use it.' },
      { p: 'If your server gets a new IP address, every customer who uses these rules has to update rule 1.' },
      { p: 'The rules do not check who is connecting, they do not cover laptops outside that network, and they do not stop other remote-control tools.' },
    ],
  },
  {
    id: 'mikrotik', words: 'router winbox روتر میکروتیک routeur', title: 'Firewall rules for MikroTik', body: [
      { p: 'These are the same outgoing rules for a customer with a MikroTik router. Export its configuration first.' },
      { code: mikrotik, copy: 'Copy the rules' },
      { steps: [
        'In WinBox, open New Terminal, press Ctrl+X for safe mode, and paste the rules.',
        'Open IP > Firewall > Filter Rules, and drag Sarvdesk 1 to 4, in that order, above every rule that drops forward traffic.',
        'Open Sarvdesk on a computer there, and check that it says Ready and that you can connect.',
        'Press Ctrl+X in the terminal again to keep the changes. If the router disconnects you before that, it takes them back.',
      ] },
      { qa: [
        ['The router says that WAN does not exist', 'The rules use the WAN interface list of the standard MikroTik setup. Add the internet port to a list named WAN under Interfaces > Interface List.'],
        ['The IPv6 lines give an error', 'IPv6 is off on that router, so you can leave them out.'],
        ['What about incoming traffic?', 'The standard MikroTik setup already blocks it. Check that no NAT rule forwards ports 21115 to 21119 to a computer.'],
        ['Can I use a name for the server?', 'Yes. Put the name in the address list in place of the number, and the router keeps the address up to date.'],
        ['Why does nothing change in my lab?', 'Computers in the same network as the server reach it directly, so the router never sees that traffic.'],
      ] },
    ],
  },
  {
    id: 'server', words: 'port firewall cloud arvan پورت فایروال', title: 'Ports on your server', body: [
      { head: ['Port', 'Used for', 'Who needs it'], rows: [
        ['TCP 21115', 'Connection test', 'Customers and technicians'],
        ['TCP and UDP 21116', 'Finding computers by ID', 'Customers and technicians'],
        ['TCP 21117', 'Relay for remote sessions', 'Customers and technicians'],
        ['TCP {port}', 'Everything in the newest apps, sign-in and this panel', 'Everyone'],
        ['TCP 22', 'Server maintenance (SSH)', 'Only your own address'],
      ] },
      { qa: [
        ['Can a stranger use my server with the details inside an app?', 'No. The server name and its public key can be read from any app, and that is normal. A session starts only when a technician signs in, and the relay carries only sessions that the server has allowed.'],
        ['Does that change anything for customers or technicians?', 'No. They connect as before, and the apps do not have to be replaced.'],
        ['Can I use the standard RustDesk app with my server?', 'As a technician, only when you sign in to it with your Sarvdesk account. Without a signed-in technician, nothing goes through the relay.'],
        ['Does the relay see what is on the screen?', 'No. It passes the session on, and the two computers encrypt it between themselves.'],
      ] },
    ],
  },
  {
    id: 'first-day', title: 'A technician\'s first day', words: 'new technician onboarding sign in app نصب کارشناس جدید nouveau', body: [
      { p: 'An admin adds the account under Users first, with the groups this technician may open.' },
      { steps: [
        'Open this panel, sign in, and scan the QR code with an authenticator app.',
        'Save the recovery codes, and change the password from the menu with your name.',
        'Open Apps and download Sarvdesk Technician.',
        'Open it and sign in under Settings > Account.',
        'Connect to a test computer of your own team before the first customer.',
      ] },
    ],
  },
  {
    id: 'team-pages', title: 'The pages under People', words: 'add user create account technician role admin team disable delete google sso oauth oidc sign-in method کاربر جدید حساب تیم مدیر ajouter utilisateur équipe', body: [
      { p: 'To add a technician:' },
      { steps: [
        'Open Users, choose Add, and enter a username and a team.',
        'Leave Admin off. An admin sees and changes everything.',
        'Under Can connect to, choose the computer groups, and save.',
        'Choose Reset password next to the new name and set a first password.',
        'Give the username and password to the technician separately. They set up their phone at the first sign-in.',
      ] },
      { head: ['Page', 'How to use it'], rows: [
        ['Users', 'Edit changes a person. Status turns the account on or off. Reset 2FA is for a lost phone. Delete also deletes the address books of that person, so turning the account off is often better.'],
        ['Teams', 'Puts users together, so that you can share an address book with all of them. A team gives no permission to connect. That is the job of computer groups.'],
        ['Active sign-ins', 'Every place where somebody is signed in now, and until when. Sign out ends that one.'],
        ['Sign-in methods', 'Optional. Lets people sign in with a company account such as Google. If you do not use this, leave the page empty.'],
      ] },
      { qa: [
        ['I want to use a sign-in method', 'Create an app at the provider, copy its client ID and client secret here, and keep Automatic registration off. With it on, anybody with an account at that provider could get an account here.'],
        ['I cannot delete an admin', 'The last admin cannot be deleted. Make somebody else an admin first.'],
      ] },
    ],
  },
  {
    id: 'people', words: 'user team کاربر utilisateur', title: 'Technicians and access', body: [
      { p: 'Give each technician their own account under People > Users, and keep admin rights for as few people as possible. Customers do not need an account.' },
      { qa: [
        ['A technician leaves the team', 'Disable the account under Users. From then on they cannot start a session. End a session that is still open by closing Sarvdesk on that computer, and change the passwords of the unattended computers they knew.'],
        ['What is the difference between teams?', 'In a shared team, members see each other\'s computers. In a standard team, only admins see them.'],
        ['Does this panel decide who can connect?', 'Yes. Only a technician who is signed in to Sarvdesk Technician can start a session, and the server checks that each time. They also need the ID and password of the computer, and in the Support app the customer has to click Accept.'],
      ] },
    ],
  },
  {
    id: 'access', words: 'permission limit دسترسی محدود permission', title: 'Limit a technician to a group of computers', body: [
      { p: 'A new technician cannot connect to any computer until an admin gives access.' },
      { steps: [
        'Under Computers > Computer groups, add a group, for example one for each customer.',
        'Under All computers, select its computers and choose Put the selected in a group.',
        'Under People > Users, edit the technician, choose Only these groups and select one or more groups.',
      ] },
      { head: ['The computer is in', 'Who can connect'], rows: [
        ['No group assigned', 'Admins, and technicians you give this access. Every new computer starts here.'],
        ['A group', 'Admins, technicians with that group, and technicians with access to all computers'],
      ] },
      { head: ['Page', 'What a technician sees'], rows: [
        ['Messages', 'Requests from the computers in their groups. No messages from the download page.'],
        ['Map', 'The online computers of their groups.'],
        ['Reports', 'Supports of the computers in their groups, also those by colleagues.'],
        ['Address books', 'Their own books, and books that were shared with them.'],
        ['Apps', 'Downloading only.'],
        ['Everything else', 'Nothing. Users, all computers, sign-ins, alerts and the server are for admins.'],
      ] },
      { qa: [
        ['Does it help if they know the password?', 'No. The server refuses the session before the computer hears of it, and admins get an alert.'],
        ['Who helps a new customer?', 'An admin. To let a technician do it, give that technician No group assigned as well.'],
        ['When does a change apply?', 'From the next session. A session that is already open continues.'],
        ['I cannot delete a group', 'There are still computers in it. Move them to another group first.'],
        ['Is this the same as sharing an address book?', 'No. An address book decides what a technician sees in the list. This decides where they can connect.'],
        ['You do not have access to this computer', 'The technician tried a computer outside their groups. Add the group under Users if they should have it.'],
      ] },
    ],
  },
  {
    id: 'security', title: 'Security: what protects you, and what to check', words: 'hack attack safe protect checklist virus smartscreen antivirus هک حمله امن محافظت چک لیست ویروس piratage attaque sécurité', body: [
      { head: ['Protection', 'What it does'], rows: [
        ['Password and phone code', 'A stolen password alone opens nothing.'],
        ['Blocked addresses', 'Too many wrong passwords block that address for a while, and you get an alert.'],
        ['Check before each session', 'The server looks at the account, the group, the block and the network before a computer hears of it.'],
        ['Encryption', 'The screen, the keys and the files are encrypted between the two computers.'],
        ['Device key', 'A computer reports with its own key, so a stranger who knows an ID cannot rename it or invent sessions.'],
      ] },
      { p: 'Check this once a month:' },
      { steps: [
        'Users: turn off the accounts nobody needs, and keep few admins.',
        'Active sign-ins and Alerts: look for addresses you do not know.',
        'Customer access: deal with the computers to check, and delete old networks.',
        'Ubuntu updates: install what is waiting.',
        'Backup: download one, and keep it and the backup key in different places outside the server.',
      ] },
      { qa: [
        ['Windows or an antivirus warns about the app', 'The app has no signing certificate yet, so Windows does not know its publisher. Give customers only the download page of your server, never a file from somewhere else.'],
        ['Who can open the Server pages?', 'Only admins. The server refuses everybody else, also when they do not use this panel.'],
        ['I think somebody got in', 'Disable the account, delete its active sign-ins, and block the computers concerned. Then look at Connections and Sign-ins, and change the passwords.'],
      ] },
    ],
  },
  {
    id: 'strangers', title: 'Somebody else has my server\'s details', words: 'key unknown computer rustdesk hack stranger relay decompile security کلید ناشناس هک clé inconnu', body: [
      { p: 'The server name and the public key can be read from any app. They are not secret, and they open no computer.' },
      { head: ['A stranger tries to', 'Result'], rows: [
        ['Connect to a customer\'s computer', 'Refused. Only a signed-in technician with access can start a session.'],
        ['Use the relay for other connections', 'Refused. The relay carries only sessions that the server allowed.'],
        ['See customers, address books or this panel', 'Not possible without an account.'],
        ['Get an ID on this server', 'Possible. The computer waits in No group assigned.'],
      ] },
      { qa: [
        ['What if I leave an unknown computer without a group?', 'Nothing happens by itself. Do not connect to it, and block it under All computers.'],
        ['Do I see every unknown computer?', 'Not always. One that was set up without the API server does not appear here. Only approved computers, under Customer access, covers those too.'],
        ['What must stay secret?', 'The private key on the server (data/server/id_ed25519), the backup key, and everybody\'s passwords and codes.'],
      ] },
    ],
  },
  {
    id: 'customer-access', words: 'فهرست مجاز whitelist white list ip wan allow block allowlist وایت لیست liste blanche', title: 'Decide which customer computers can be reached', body: [
      { p: 'Computers > Customer access has two rules for customer computers. Both are off at first. Technicians are not limited by them and can work from anywhere.' },
      { head: ['Rule', 'A computer can be reached when'], rows: [
        ['Only from my list of networks', 'It is connected from an internet (WAN) address in your list'],
        ['Only approved computers', 'You approved it, it is in a group, or it is in an admin\'s address book'],
        ['Block', 'You unblock it. This works with both rules off too.'],
      ] },
      { steps: [
        'Add the WAN address of each customer\'s office. On a computer there, any what is my IP website shows it.',
        'Look at Computers to check. It shows which computers would be left out.',
        'Turn on Only from my list of networks.',
        'For an emergency, choose for how long every network is allowed. After that the list counts again by itself.',
      ] },
      { qa: [
        ['What happens to a computer that is not allowed?', 'It still appears in this panel, so you can approve it, but nobody can connect to it. An open session ends within about 15 seconds.'],
        ['A customer got a new address from their internet provider', 'Their computer appears under Computers to check. Choose Allow its network, and delete the old address.'],
        ['A customer is on mobile internet', 'Mobile addresses change often and are shared with strangers. Allow every network for an hour instead.'],
        ['Can a blocked computer come back?', 'Only with a new ID, for example after Windows is installed again. With Only approved computers on, that new ID has to be approved too.'],
        ['Is this the firewall of the server?', 'No. The Sarvdesk server checks it before every session. A firewall cannot tell customers from technicians, because both use the same ports.'],
        ['A new customer needs help right now', 'With Only approved computers on, an admin approves the computer first. That takes one click.'],
      ] },
    ],
  },
  {
    id: 'leaving', title: 'A technician leaves, or a laptop is lost', words: 'stolen fired offboarding دزدیده سرقت volé', body: [
      { steps: [
        'Under Users, disable the account. From then on it cannot start a session.',
        'Under Active sign-ins, delete the entries of that person.',
        'Change the passwords of the unattended computers they knew.',
        'Look at Activity > Connections for the last days.',
        'If only the laptop is lost, reset the password and 2FA, then enable the account again.',
      ] },
    ],
  },
  {
    id: 'account', words: 'password change dark language رمز mot de passe', title: 'Your own account and this panel', body: [
      { qa: [
        ['How do I change my password?', 'Open the menu with your name in the top corner and choose Change password. After that you are signed out everywhere, also in Sarvdesk Technician, so sign in again with the new one.'],
        ['I forgot my password', 'Another admin sets a new one next to your name under Users. If you are the only admin, run on the server: cd /docker/sarvdesk && docker compose exec api ./apimain reset-admin-pwd NEW-PASSWORD'],
        ['How do I sign out of Sarvdesk Technician?', 'Choose Logout on the left of the main window, or under Settings > Account. In this panel, use the menu with your name.'],
        ['How do I change the language or the dark mode?', 'Use the two buttons in the top corner. Each browser remembers its own choice.'],
        ['I see a sign-in that was not me', 'Change your password right away. That also ends the other sign-in. Then look at Sign-ins for the address it came from.'],
      ] },
    ],
  },
  {
    id: 'my-pages', title: 'The pages under My account', words: 'profile email recovery codes new phone my computers گوشی تازه téléphone', body: [
      { p: 'These pages are only about you. A technician without admin rights sees them together with Messages, Apps and Help.' },
      { head: ['Page', 'How to use it'], rows: [
        ['My details', 'Change your password, get new recovery codes, or move two-factor sign-in to a new phone.'],
        ['My computers', 'Computers on which you signed in to the app yourself'],
        ['My saved computers', 'Your own address book entries. Add, edit or connect here.'],
        ['My address books', 'Create your own books and share them with a person or a team.'],
        ['Tags', 'Your own colored labels'],
        ['Sign-ins', 'When and from where your account was used. Look here if you suspect somebody else.'],
      ] },
    ],
  },
  {
    id: 'two-factor', words: '2fa authenticator phone code lost گوشی کد téléphone', title: 'Two-factor sign-in', body: [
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
    id: 'problems', words: 'error offline slow cannot connect خطا کند erreur lent', title: 'When a connection fails', body: [
      { qa: [
        ['Sarvdesk does not say Ready', 'The computer cannot reach {server}. Open this page\'s address in its browser: if that fails too, check its internet connection and the firewall. The app needs only TCP {port}, like a website.'],
        ['The panel says online, but the app is not ready', 'That computer has an older app, which also needs ports 21116 and 21117. Download the newest app there, which works by HTTPS only.'],
        ['The download page does not open in Chrome, but other sites do', 'Update the server first, because older versions could not be reached from some networks. If it still fails, try another internet connection, such as a phone hotspot, to see whether the network is the cause.'],
        ['The ID is offline', 'Sarvdesk is closed, the computer is asleep, or it lost its connection.'],
        ['Key mismatch', 'The app was made for another server. Download it again from your own page.'],
        ['This computer is not in an allowed network', 'The customer is outside your list of networks. Add the address under Customer access, or allow every network for an hour.'],
        ['This computer is not approved yet, or is blocked', 'Approve or unblock it under Customer access.'],
        ['Sign in first, then connect', 'Sign in to Sarvdesk Technician under Settings > Account. If you are signed in, sign out and in again, and check under Users that your account is enabled.'],
        ['The server could not check your sign-in', 'The admin panel is not running, so nobody can start a session. Restart the server.'],
        ['Wrong password', 'The one-time password changes. Ask the customer to read the one on their screen now.'],
        ['The session is slow', 'Lower the image quality in the session\'s display menu, and check the upload speed at both ends.'],
        ['Too many failed attempts', 'The address is blocked for 30 minutes. Wait, or restart the service on the server.'],
      ] },
    ],
  },
  {
    id: 'apps', words: 'exe upload version publish download page آپلود نسخه', title: 'Apps and new versions', body: [
      { p: 'The Apps page keeps the newest version of each app. Customers always use the same link, which ends in /download, and get the newest Support app there without an account.' },
      { steps: [
        'Try the new version on a lab computer first.',
        'Open Apps, choose the file, and check the app and the version.',
        'Choose Upload and enter your two-factor code. The new version is public right away.',
        'Open the customer link and download the app once yourself, to be sure.',
      ] },
      { qa: [
        ['In which language does the download page open?', 'In Persian. Customers can change to English at the top, and you can send the English page with ?lang=en at the end of the link.'],
        ['Do installed apps update by themselves?', 'No. They keep their version until someone downloads and opens the new one. The ID stays the same when it is installed over the old version.'],
        ['Can customers ask for a Mac or phone version?', 'Yes. The page says that only Windows is available now, and has a form. What they write arrives under Messages, and by email when email alerts are on.'],
        ['Where do technicians get their app?', 'They sign in to this panel and open Apps. The Technician app is never on the public page.'],
        ['In which languages is the Technician app?', 'English, French and Persian, like this panel. Choose one at the bottom left of its window. The customer apps have English and Persian.'],
        ['What do people who get an app have to know about the license?', 'Sarvdesk is based on RustDesk and has the same license, AGPL-3.0. They may ask for the source, and the page {server}/license says where it is. Tell customers that address, for example in your contract.'],
        ['Windows shows a warning about an unknown publisher', 'It appears until the apps are signed. For customers with Active Directory, see Sign the apps for Active Directory customers.'],
        ['The new version has a problem', 'Upload the previous file again. Keep a copy of every version you publish.'],
      ] },
    ],
  },
  {
    id: 'report', title: 'Support reports', words: 'report excel xlsx export statistics invoice billing month description note گزارش اکسل صورتحساب آمار ماهانه یادداشت rapport facture statistiques', body: [
      { p: 'Activity > Reports shows which customers needed the most support, how long it took and what it was about. An admin sees everybody. A technician sees only the supports of computers in their own groups, and can change only their own descriptions.' },
      { steps: [
        'Choose a period, or your own dates.',
        'If you like, choose one customer group or one technician.',
        'Click a name in the ranking to see its details.',
        'Choose Export to Excel. The file has what is on the page: one sheet for groups, computers, technicians and each support.',
      ] },
      { qa: [
        ['Where does the description come from?', 'From the technician, who can write it when a session ends, or here at any time by clicking the text. If nobody wrote one, the help request of that customer is shown.'],
        ['How does the app ask for it?', 'In Sarvdesk Technician, open Settings > General and turn on the note at the end of a connection. The technician must be signed in.'],
        ['What counts as one support?', 'All connections of one technician to one computer with less than ten minutes between them, for example the screen and a file transfer.'],
        ['The time is missing or a support says Not ended yet', 'The session is still open, or the computer lost its connection and could not report the end. Such a support counts, but without its time.'],
        ['A customer is under No group assigned', 'Put its computers in a group under All computers. The report uses the group that a computer has now, also for older supports.'],
      ] },
    ],
  },
  {
    id: 'activity-pages', title: 'The pages under Activity', words: 'log history report connection file transfer sign-in export گزارش تاریخچه rapport historique', body: [
      { head: ['Page', 'How to use it'], rows: [
        ['Connections', 'Who connected to which computer, from which address, and when it started and ended. Not completed means that somebody tried and the session did not start.'],
        ['File transfers', 'File names, the number of files and the direction. The files themselves are not kept.'],
        ['Sign-ins', 'Each sign-in to this panel and to Sarvdesk Technician, with the time and address.'],
      ] },
      { p: 'To make a report for a customer, search for the ID of the computer under Connections and choose Export. The file opens in Excel. A deleted entry cannot be brought back.' },
    ],
  },
  {
    id: 'history', words: 'log audit report گزارش journal', title: 'Who did what, and when', body: [
      { qa: [
        ['Where do I see who connected to a customer?', 'Under Activity > Connections, with the technician, the computer, the start and the end.'],
        ['Where do I see copied files?', 'Under Activity > File transfers. It shows the names and the direction, not the contents.'],
        ['How do I sign somebody out?', 'Delete the entry under Active sign-ins. To keep the person out, disable the account under Users.'],
      ] },
    ],
  },
  {
    id: 'alerts', words: 'smtp mail email gmail ایمیل courriel', title: 'Alerts', body: [
      { p: 'Admins see alerts in the top corner of this panel, and the bell shows the ones you have not read. The Alerts page keeps the last 500, with a search. The server can also email them. Set that up under Email alerts.' },
      { steps: [
        'Enter your mail provider\'s SMTP server, port and encryption. Port 587 uses STARTTLS and port 465 uses TLS.',
        'Enter the mailbox\'s username and password. If the mailbox has two-factor sign-in, make an app password for Sarvdesk at your provider.',
        'Enter who gets the alerts, then choose Send a test.',
        'When the test arrives, turn alerts on and save.',
      ] },
      { qa: [
        ['When do I get one?', 'A panel sign-in from a new address, a blocked address, wrong two-factor codes after the right password, a recovery code used, two-factor set up or reset, a new admin, a help request or message from a customer, a new app uploaded, changed alert settings, a new backup key, a failed backup, changed rules for customer access, and a new computer that waits for approval.'],
        ['The test says the password was refused', 'Many providers refuse the normal password here. Use an app password, or ask the provider to allow SMTP for this mailbox.'],
        ['The test says it could not connect', 'Check the server name and port. Many data centers block outgoing mail ports until you ask, so contact yours if both 587 and 465 fail.'],
        ['The test is sent but never arrives', 'Look in the junk folder, and use a sender address that belongs to the mailbox.'],
        ['Will I hear if the whole server is down?', 'No. A server that is off cannot send mail. Use a separate monitoring service that checks it from outside.'],
      ] },
    ],
  },
  {
    id: 'status', words: 'cpu memory disk ram', title: 'How the server is doing', body: [
      { p: 'Server status shows the processor, memory and disk of the server, and whether its services answer.' },
      { qa: [
        ['The disk is almost full', 'Download old backups and uploaded files you want to keep, then enlarge the disk at your provider. A full disk stops new sign-ins, history and backups.'],
        ['The processor is busy for a long time', 'Sessions through the relay use it most. If it stays above 80% on normal days, choose a server with more cores.'],
        ['A service does not answer', 'On the server, run: cd /docker/sarvdesk && docker compose up -d'],
      ] },
    ],
  },
  {
    id: 'updates', words: 'linux reboot patch آپدیت', title: 'Ubuntu updates', body: [
      { p: 'Ubuntu updates shows what is waiting for the server and installs it. Leave automatic updates on, and use the buttons when you do not want to wait.' },
      { steps: [
        'Make a backup, and choose a quiet hour. Remote sessions may stop for a minute.',
        'Open Ubuntu updates and choose Update now. Enter your two-factor code.',
        'If a restart is needed, choose Restart the server. The panel comes back after about two minutes.',
      ] },
      { qa: [
        ['What happens automatically?', 'Ubuntu installs updates every day. If one needs a restart, the server restarts at the hour you choose.'],
        ['Some updates stay in the list', 'Ubuntu gives out some updates in stages, so they arrive a few days later by themselves.'],
        ['Does this update Sarvdesk too?', 'No. Sarvdesk itself is updated with install-server.sh.'],
        ['An update failed', 'Read the log on the page, and try again after a few minutes. If it fails again, run on the server: sudo apt update && sudo apt upgrade'],
      ] },
    ],
  },
  {
    id: 'backup', words: 'restore export پشتیبان بکاپ restaurer', title: 'Backups', body: [
      { p: 'A backup holds the accounts, two-factor sign-in, address books, devices, history, mail settings and the server key. It is always encrypted, and only your backup key opens it.' },
      { steps: [
        'Open Backup and choose Make a backup key. Store the key in a password manager or on paper, away from the server and the mailbox.',
        'Choose daily or weekly, turn on Email the backup, and save.',
        'Choose Back up now once, and check that the file arrives.',
        'A few times a year, restore a backup on the lab server to be sure it works.',
      ] },
      { qa: [
        ['I lost the backup key', 'Make a new one and back up again right away. Backups made with the old key cannot be opened any more.'],
        ['The email has no attachment', 'The backup is over 14 MB, which many mail servers refuse. Download it from the Backup page.'],
        ['Are the apps in the backup?', 'No. Upload them again on the new server.'],
        ['How many are kept?', 'The newest 14 stay on the server. Keep copies somewhere else too, because they are lost with the server.'],
      ] },
    ],
  },
  {
    id: 'move', words: 'migrate transfer انتقال مهاجرت migrer', title: 'Move to another server', body: [
      { p: 'Installed apps know the server by its name and its key. If they use a name, such as id.example.com, they follow you to the new server by themselves. If they use a number, such as 203.0.113.10, every app has to be replaced after a move.' },
      { steps: [
        'Prepare the new server with sarvdesk-setup.sh, using the same names as the old one, and then install-server.sh.',
        'On the old server, choose Back up now and download the file.',
        'On the new server, open Backup, and upload the file under Restore from another server.',
        'On the new server, run: cd /docker/sarvdesk && bash install-server.sh restore',
        'Sign in on the new server with your usual username, password and code, and check Computers and Users.',
        'Upload the apps again under Apps.',
        'Change the DNS record of the server name, and of the panel name, to the new address.',
        'When the computers are online on the new server, turn the old one off.',
      ] },
      { p: 'Lower the DNS record\'s time to live to 5 minutes the day before, so the apps follow quickly. Sessions and changes made on the old server after the backup do not move.' },
    ],
  },
  {
    id: 'server-tools', title: 'Server tools', words: 'command advanced relay usage blocklist speed traffic دستور پیشرفته مصرف commande', body: [
      { p: 'This page is for experts. Sarvdesk works without it, and a wrong setting here can stop connections. A setting made here may be lost when the server restarts.' },
      { steps: [
        'Check that both servers show Available at the top.',
        'Under Simple, open Usage to see which addresses use the relay now, and how much.',
        'Use Advanced only when somebody who knows the server gives you an exact command.',
      ] },
      { p: 'To keep out one computer, use Block under All computers. To allow only some networks, use Customer access.' },
    ],
  },
  {
    id: 'care', title: 'Looking after the server', body: [
      { steps: [
        'Turn on scheduled backups, and keep a copy away from the server.',
        'Never share data/server/id_ed25519. If it is lost, every installed app has to be replaced.',
        'Try updates on the lab server before the live one.',
      ] },
    ],
  },
]
