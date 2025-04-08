class header:
    def _header(service_name):
        """
        generate service content
        """
        return f"""
/// Auto-generated file 
package {service_name}
"""

    def _import(service_name):
        return f"""
    
import (
	"MythicStone/v2/Interface"
	"MythicStone/v2/services/{service_name}/api"
)
"""
