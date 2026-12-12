package serverHandler

import (
	"mjpclab.dev/ghfs/src/shimgo"
	"net/http"
	"strconv"
)

func writeMutateJson(w http.ResponseWriter, status int, success bool) {
	result := `{"success":false}`
	if success {
		result = `{"success":true}`
	}

	header := w.Header()
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("Content-Length", strconv.Itoa(len(result)))
	w.WriteHeader(status)
	w.Write([]byte(result))
}

func failMutate(w http.ResponseWriter, session *sessionContext, data *responseData, status int) (outputted bool) {
	if session.wantJson {
		writeMutateJson(w, status, false)
		return true
	}
	data.Status = status
	return false
}

func (h *aliasHandler) parseMutateNames(r *http.Request) (names []string, ok bool) {
	if h.logError(r.ParseForm()) {
		return nil, false
	}
	names, ok = r.Form["name"]
	return
}

func (h *aliasHandler) mutate(w http.ResponseWriter, r *http.Request, session *sessionContext, data *responseData) (outputted bool) {
	if data.Status != http.StatusOK {
		return failMutate(w, session, data, data.Status)
	}

	if r.Method != shimgo.Net_Http_MethodPost {
		w.Header().Set("Allow", shimgo.Net_Http_MethodPost)
		return failMutate(w, session, data, http.StatusMethodNotAllowed)
	}

	var success bool
	switch {
	case session.isUpload:
		if !data.CanUpload {
			return failMutate(w, session, data, http.StatusForbidden)
		}
		success = h.saveUploadFiles(data.AuthUserName, h.dir+session.aliasReqPath, data.CanMkdir, data.CanDelete, data.AliasSubItems, r)
	case session.isMkdir:
		if !data.CanMkdir {
			return failMutate(w, session, data, http.StatusForbidden)
		}
		names, hasNames := h.parseMutateNames(r)
		if !hasNames {
			return failMutate(w, session, data, http.StatusBadRequest)
		}
		success = h.mkdirs(data.AuthUserName, h.dir+session.aliasReqPath, names, data.AliasSubItems, r)
	case session.isDelete:
		if !data.CanDelete {
			return failMutate(w, session, data, http.StatusForbidden)
		}
		names, hasNames := h.parseMutateNames(r)
		if !hasNames {
			return failMutate(w, session, data, http.StatusBadRequest)
		}
		success = h.deleteItems(data.AuthUserName, h.dir+session.aliasReqPath, names, data.AliasSubItems, r)
	}

	if !success {
		return failMutate(w, session, data, http.StatusInternalServerError)
	}

	if session.wantJson {
		writeMutateJson(w, http.StatusOK, true)
		return true
	}

	reqPath := session.prefixReqPath
	ctxQsList := r.Form["contextquerystring"]
	ctxQsListLen := len(ctxQsList)
	if ctxQsListLen > 0 {
		ctxQs := ctxQsList[ctxQsListLen-1]
		if len(ctxQs) > 0 {
			reqPath += ctxQs
		}
	}
	http.Redirect(w, r, reqPath, http.StatusFound)
	return true
}
