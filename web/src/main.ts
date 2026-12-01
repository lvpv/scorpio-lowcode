import { createApp } from 'vue'
import {
  Button,
  Checkbox,
  CheckboxGroup,
  ConfigProvider,
  Empty,
  Input,
  InputPassword,
  Modal,
  Pagination,
  Radio,
  RadioGroup,
  Result,
  Spin,
} from '@arco-design/web-vue'
import '@arco-design/web-vue/dist/arco.css'
import App from './App.vue'
import router from './router'
import { setAuthFailureHandler } from './api/http'
import { markPasswordInterrupted, rememberAuthFailure } from './session/failure'
import { loginRedirect } from './session/guard'
import { initAppearance } from './session/appearance'
import { session } from './session/store'
import './styles/base.css'

initAppearance()

setAuthFailureHandler((error, info) => {
  if (error.code === 'MUST_CHANGE_PASSWORD') {
    if (session.value) session.value = { ...session.value, mustChangePassword: true }
    if (info.intent === 'action') markPasswordInterrupted()
    if (router.currentRoute.value.path !== '/change-password') void router.push('/change-password')
    return
  }
  const returnTo = router.currentRoute.value.fullPath
  if (session.value) rememberAuthFailure(returnTo)
  session.value = null
  if (router.currentRoute.value.path !== '/login') {
    const decision = loginRedirect(returnTo)
    void router.push({ path: decision.path, query: decision.query })
  }
})

const app = createApp(App)
app.component('AButton', Button)
app.component('ACheckbox', Checkbox)
app.component('ACheckboxGroup', CheckboxGroup)
app.component('AConfigProvider', ConfigProvider)
app.component('AEmpty', Empty)
app.component('AInput', Input)
app.component('AInputPassword', InputPassword)
app.component('AModal', Modal)
app.component('APagination', Pagination)
app.component('ARadio', Radio)
app.component('ARadioGroup', RadioGroup)
app.component('AResult', Result)
app.component('ASpin', Spin)
app.use(router).mount('#app')
