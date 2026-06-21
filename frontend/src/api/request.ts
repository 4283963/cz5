import axios from 'axios'
import { ElMessage } from 'element-plus'

const request = axios.create({
  baseURL: '/api',
  timeout: 10000
})

request.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error('Request error:', error)
    ElMessage.error(error.response?.data?.error || '请求失败，请稍后重试')
    return Promise.reject(error)
  }
)

export default request
