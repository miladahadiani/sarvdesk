export const connectByClient = (id) => {
  // Opens the installed Sarvdesk Technician. The prefix is the app's name in small letters.
  let a = document.createElement('a')
  a.href = `sarvdesktechnician://${id}`
  a.target = '_self'
  a.click()

}
