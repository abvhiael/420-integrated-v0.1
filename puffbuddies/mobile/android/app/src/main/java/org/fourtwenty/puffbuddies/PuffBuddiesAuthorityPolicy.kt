package org.fourtwenty.puffbuddies

import java.net.URI

object PuffBuddiesAuthorityPolicy {
    val baselineActions = setOf("BLOCK","REPORT","UNMATCH","DEACTIVATE","DELETE_REQUEST")
    private val forbidden = setOf("FORCE_MATCH","FORCE_UNBLOCK","ADMIN_MATCH","BLOCK_OVERRIDE","UNSUSPEND","UNBAN")

    fun validateGeneration(current:Int,next:Int):Boolean {
        require(next >= current) { "stale authority generation" }
        return next > current
    }
    fun validateAction(action:String) { require(!forbidden.contains(action)) { "mobile client cannot manufacture PuffBuddies authority" } }
    fun validateApi(value:String) {
        val uri=URI(value)
        require(uri.scheme=="https" && !uri.host.isNullOrBlank() && uri.userInfo==null && uri.query==null && uri.fragment==null && uri.path=="/api/puffbuddies/v1") { "Canonical HTTPS PuffBuddies API required" }
    }
    fun routeLink(value:String,host:String):String? = try {
        val u=URI(value)
        val allowed=setOf("/matches","/messages","/notifications","/profile","/settings")
        if(u.scheme=="https" && u.host==host && u.port==-1 && u.userInfo==null && u.query==null && u.fragment==null && u.rawPath in allowed) u.path.removePrefix("/") else null
    } catch(_:Exception){null}
}
