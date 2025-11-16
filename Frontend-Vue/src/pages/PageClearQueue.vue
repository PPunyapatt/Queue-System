<template>
    <TopBar title="IT 05-3" />
    <v-container class="fill-height d-flex flex-column justify-center align-center">
        <v-btn color="primary" class="btn mb-10" @click="resetQueue">ล้างคิว</v-btn>
        <div class="text-h5 mb-2">หมายเลขคิวปัจจุบัน</div>
        <div class="text-h1 mb-15">{{ state.queue_number }}</div>
        <v-btn color="primary" class="btn" @click="go">กลับไปหน้ารับบัตรคิว</v-btn>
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

    <SnackBar
      v-model:show="state.snackAlert" 
      :message="state.message"
    />
</template>


<script setup>
import { useRouter } from 'vue-router'
import { reactive, onMounted } from 'vue'
import service from "../services/api-services"
import Alert from "../components/Alert.vue"
import Loading from "../components/Loading.vue"
import SnackBar from "../components/SnackBar.vue"
import TopBar from '../components/TopBar.vue'
const router = useRouter()
const state = reactive({ 
    loading: false,
    queue_number: "",
    snackAlert: false
})
function go() { router.push('/') }

async function getCurrentQueue() {
    state.loading = true
    try {
        var response = await service.getQueue()
        var data = response.data.data
        console.log("response: ", data);
        state.queue_number = data
        
    } catch (e) {
        console.log("e: ", e);
        if (e?.response?.data?.error_message != undefined) {
            state.message = e.response.data.error_message
        } else {
            state.message = e.message
        }
        
        state.alert = true
        console.log("state.alert: ", state.alert,"\nstate.message: ", state.message);
        
    } finally {
        state.loading = false
    }
}

async function resetQueue() {
    state.loading = true
    try {
        var response = await service.resetQueue()
        var data = response.data.message
        state.message = data
        state.queue_number = "00"
        state.snackAlert = true
    } catch (e) {
        if (e?.response?.data?.error_message != undefined) {
            state.message = e.response.data.message
        } else {
            state.message = e.message
        }
        state.alert = true
    } finally {
        state.loading = false
    }
}

onMounted(() => {
    getCurrentQueue()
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

/* .v-app-bar-title {
  text-align: center;
  width: 100%;
} */
</style>