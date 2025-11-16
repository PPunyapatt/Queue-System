<template>
    <TopBar title="IT 05-2" />
    <v-container class="fill-height d-flex flex-column justify-center align-center">
        <div class="text-h4 mb-6">หมายเลขคิว</div>
        <div class="text-h1 mb-6">{{ state.queue_number }}</div>
        <div class="text-h6 mt-2 mb-8">วันที่ : {{ state.date }} เวลา {{ state.time }} น. </div>
        <v-btn color="primary" class="btn" @click="go">กลับไปหน้ารับบัตรคิวคิว</v-btn>
    </v-container>


    <Alert
      v-model:show="state.alert"
      title="Error"
      :message="state.message"
      @close="go"
    />

    <Loading
      v-model:show="state.loading"
    />
</template>


<script setup>
import { useRouter } from 'vue-router'
import { reactive, onMounted } from 'vue'
import { format, parseISO } from "date-fns";
import service from "../services/api-services"
import Alert from "../components/Alert.vue"
import Loading from "../components/Loading.vue"
import TopBar from '../components/TopBar.vue'
const state = reactive({ 
    date: "",
    time: "",
    queue_number: "",
    loading: false,
    message: "",
    alert: false
})

const router = useRouter()
function go() { 
    router.push('/it05-1') 
}

async function getQueue() {
    state.loading = true
    try {
        var response = await service.getQueueIncr()
        var data = response.data.data
        const date = parseISO(data.created_at)
        state.date = format(date, 'dd/MM/yyyy')
        state.time = format(date, 'HH:mm')
        state.queue_number = data.queue_number
        
    } catch (e) {
        if (e?.response?.data?.error_message != undefined) {
            state.message = e.response.data.error_message
        } else {
            state.message = e.message
        }
        state.alert = true
    } finally {
        state.loading = false
    }
}

onMounted(() => {
    getQueue()
})
</script>


<style scoped>
.fill-height {
    height: 100vh;
    margin-top: 15vh;
}

.text-h1 {
    font-size: 10vw !important;
}

.btn {
    width: 300px;
}
</style>