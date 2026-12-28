#!/bin/sh
# linkblob.sh LIBS OUT.elf: link the controller's own calls out of Espressif's
# library, for btsig -direct. LIBS is the libs directory of an esp-wifi-sys-*
# crate. T is the toolchain's prefix. What the library asks of the firmware is
# left unresolved: only the bytes of the calls are read, never run.
set -e
T=${T:-xtensa-esp32s3-elf-}
want=""
for f in btdm_osi_funcs_register btdm_controller_init btdm_controller_enable \
    btdm_controller_deinit btdm_controller_enable_sleep btdm_wakeup_request \
    btdm_in_wakeup_requesting_set btdm_power_state_active btdm_lpclk_select_src \
    btdm_lpclk_set_div coex_pti_v2 API_vhci_host_check_send_available \
    API_vhci_host_send_packet API_vhci_host_register_callback; do
    want="$want -u $f"
done
# shellcheck disable=SC2086
"${T}ld" -Ttext=0x42000000 -Tdata=0x3fc90000 -e 0 --noinhibit-exec \
    --unresolved-symbols=ignore-all -z muldefs $want -o "$2" \
    --start-group "$1"/*.a --end-group 2>/dev/null
