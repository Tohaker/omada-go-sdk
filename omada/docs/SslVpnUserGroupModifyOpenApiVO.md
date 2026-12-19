# SslVpnUserGroupModifyOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RadiusAttribute** | Pointer to **string** | Attribute value used for radius authentication. It should contain 0 to 20 characters. | [optional] 
**ResourceGroupList** | **[]string** | Resource group ID list of the SSL VPN user group. Resource group can be created using &#39;Create SSL VPN resource group&#39; interface, and Resource group ID can be obtained from &#39;Get resource group list for SSL VPN server&#39; interface. | 

## Methods

### NewSslVpnUserGroupModifyOpenApiVO

`func NewSslVpnUserGroupModifyOpenApiVO(resourceGroupList []string, ) *SslVpnUserGroupModifyOpenApiVO`

NewSslVpnUserGroupModifyOpenApiVO instantiates a new SslVpnUserGroupModifyOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSslVpnUserGroupModifyOpenApiVOWithDefaults

`func NewSslVpnUserGroupModifyOpenApiVOWithDefaults() *SslVpnUserGroupModifyOpenApiVO`

NewSslVpnUserGroupModifyOpenApiVOWithDefaults instantiates a new SslVpnUserGroupModifyOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRadiusAttribute

`func (o *SslVpnUserGroupModifyOpenApiVO) GetRadiusAttribute() string`

GetRadiusAttribute returns the RadiusAttribute field if non-nil, zero value otherwise.

### GetRadiusAttributeOk

`func (o *SslVpnUserGroupModifyOpenApiVO) GetRadiusAttributeOk() (*string, bool)`

GetRadiusAttributeOk returns a tuple with the RadiusAttribute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadiusAttribute

`func (o *SslVpnUserGroupModifyOpenApiVO) SetRadiusAttribute(v string)`

SetRadiusAttribute sets RadiusAttribute field to given value.

### HasRadiusAttribute

`func (o *SslVpnUserGroupModifyOpenApiVO) HasRadiusAttribute() bool`

HasRadiusAttribute returns a boolean if a field has been set.

### GetResourceGroupList

`func (o *SslVpnUserGroupModifyOpenApiVO) GetResourceGroupList() []string`

GetResourceGroupList returns the ResourceGroupList field if non-nil, zero value otherwise.

### GetResourceGroupListOk

`func (o *SslVpnUserGroupModifyOpenApiVO) GetResourceGroupListOk() (*[]string, bool)`

GetResourceGroupListOk returns a tuple with the ResourceGroupList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceGroupList

`func (o *SslVpnUserGroupModifyOpenApiVO) SetResourceGroupList(v []string)`

SetResourceGroupList sets ResourceGroupList field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


