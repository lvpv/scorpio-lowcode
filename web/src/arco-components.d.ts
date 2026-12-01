import type {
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

declare module 'vue' {
  export interface GlobalComponents {
    AButton: typeof Button
    ACheckbox: typeof Checkbox
    ACheckboxGroup: typeof CheckboxGroup
    AConfigProvider: typeof ConfigProvider
    AEmpty: typeof Empty
    AInput: typeof Input
    AInputPassword: typeof InputPassword
    AModal: typeof Modal
    APagination: typeof Pagination
    ARadio: typeof Radio
    ARadioGroup: typeof RadioGroup
    AResult: typeof Result
    ASpin: typeof Spin
  }
}

export {}
