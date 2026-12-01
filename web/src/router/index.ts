import { createRouter, createWebHistory } from 'vue-router'
import { guardDecision } from '@/session/guard'
import { refreshSession, session, sessionReady } from '@/session/store'
import AuditView from '@/views/AuditView.vue'
import ChangePasswordView from '@/views/ChangePasswordView.vue'
import DictDetailView from '@/views/DictDetailView.vue'
import DictsView from '@/views/DictsView.vue'
import FileRulesView from '@/views/FileRulesView.vue'
import HomeView from '@/views/HomeView.vue'
import LoginView from '@/views/LoginView.vue'
import NotFoundView from '@/views/NotFoundView.vue'
import OrgUnitDetailView from '@/views/OrgUnitDetailView.vue'
import OrgUnitsView from '@/views/OrgUnitsView.vue'
import PersonDetailView from '@/views/PersonDetailView.vue'
import PersonsView from '@/views/PersonsView.vue'
import RoleDetailView from '@/views/RoleDetailView.vue'
import RolesView from '@/views/RolesView.vue'
import ShellLayout from '@/views/ShellLayout.vue'
import TenantsView from '@/views/TenantsView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginView },
    { path: '/change-password', component: ChangePasswordView },
    {
      path: '/',
      component: ShellLayout,
      children: [
        { path: '', component: HomeView },
        { path: 'tenants', component: TenantsView },
        { path: 'org-units', component: OrgUnitsView },
        { path: 'org-units/:orgUnitId', component: OrgUnitDetailView },
        { path: 'persons', component: PersonsView },
        { path: 'persons/:personId', component: PersonDetailView },
        { path: 'roles', component: RolesView },
        { path: 'roles/:roleId', component: RoleDetailView },
        { path: 'dicts', component: DictsView },
        { path: 'dicts/:dictId', component: DictDetailView },
        { path: 'audit-logs', component: AuditView },
        { path: 'file-rules', component: FileRulesView },
        { path: ':pathMatch(.*)*', component: NotFoundView },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  if (!sessionReady.value) {
    try {
      await refreshSession()
    } catch {
      sessionReady.value = true
    }
  }
  const decision = guardDecision(to.fullPath, session.value)
  if (decision.type === 'redirect') {
    return { path: decision.path, query: decision.query }
  }
  return true
})

export default router
