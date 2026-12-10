<script setup lang="ts">
import { onLaunch } from '@dcloudio/uni-app'
import { useAuth } from '@/store/auth'

const { init } = useAuth()

onLaunch(() => {
  // 启动时若本地有 token 则回查用户，失败静默（request 层会清 token）。
  void init()
})
</script>

<style>
page {
  background-color: #f7f3ec;
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
  color: #2b1810;
}
</style>
