# ClientBatchSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | Pointer to [**ClientQueryFiltersOpenApiVO**](ClientQueryFiltersOpenApiVO.md) | Same filter set accepted by the client grid query (POST .../clients). Ignored when selectAll is not true. | [optional] 
**HideHealthUnsupported** | Pointer to **bool** | Same meaning as the client grid query&#39;s field of the same name. Ignored when selectAll is not true. | [optional] 
**IpSetting** | Pointer to [**ClientBatchIPSetting**](ClientBatchIPSetting.md) | Setting of ip. | [optional] 
**LockToAp** | Pointer to [**ClientLockToApMacListSetting**](ClientLockToApMacListSetting.md) | Setting of lock to ap. | [optional] 
**MacList** | Pointer to **[]string** | When selectAll is false (default): the target client MAC list (1..N). When selectAll is true: the MAC addresses to exclude from the matched set (may be empty). | [optional] 
**RateLimit** | Pointer to [**ClientRateLimitSetting**](ClientRateLimitSetting.md) | Setting of rate limit. | [optional] 
**Scope** | Pointer to **int32** | Client range selectAll resolves against, 0: all, 1: online(default), 2: offline, 3: blocked. Ignored when selectAll is not true. | [optional] 
**SearchKey** | Pointer to **string** | Same fuzzy search applied by the client grid query (POST .../clients). Ignored when selectAll is not true. | [optional] 
**SelectAll** | Pointer to **bool** | false (default): macList is the target set. true: the target set is every client matching scope/filters/searchKey/hideHealthUnsupported, minus macList. | [optional] 

## Methods

### NewClientBatchSetting

`func NewClientBatchSetting() *ClientBatchSetting`

NewClientBatchSetting instantiates a new ClientBatchSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchSettingWithDefaults

`func NewClientBatchSettingWithDefaults() *ClientBatchSetting`

NewClientBatchSettingWithDefaults instantiates a new ClientBatchSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *ClientBatchSetting) GetFilters() ClientQueryFiltersOpenApiVO`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ClientBatchSetting) GetFiltersOk() (*ClientQueryFiltersOpenApiVO, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ClientBatchSetting) SetFilters(v ClientQueryFiltersOpenApiVO)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ClientBatchSetting) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetHideHealthUnsupported

`func (o *ClientBatchSetting) GetHideHealthUnsupported() bool`

GetHideHealthUnsupported returns the HideHealthUnsupported field if non-nil, zero value otherwise.

### GetHideHealthUnsupportedOk

`func (o *ClientBatchSetting) GetHideHealthUnsupportedOk() (*bool, bool)`

GetHideHealthUnsupportedOk returns a tuple with the HideHealthUnsupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideHealthUnsupported

`func (o *ClientBatchSetting) SetHideHealthUnsupported(v bool)`

SetHideHealthUnsupported sets HideHealthUnsupported field to given value.

### HasHideHealthUnsupported

`func (o *ClientBatchSetting) HasHideHealthUnsupported() bool`

HasHideHealthUnsupported returns a boolean if a field has been set.

### GetIpSetting

`func (o *ClientBatchSetting) GetIpSetting() ClientBatchIPSetting`

GetIpSetting returns the IpSetting field if non-nil, zero value otherwise.

### GetIpSettingOk

`func (o *ClientBatchSetting) GetIpSettingOk() (*ClientBatchIPSetting, bool)`

GetIpSettingOk returns a tuple with the IpSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpSetting

`func (o *ClientBatchSetting) SetIpSetting(v ClientBatchIPSetting)`

SetIpSetting sets IpSetting field to given value.

### HasIpSetting

`func (o *ClientBatchSetting) HasIpSetting() bool`

HasIpSetting returns a boolean if a field has been set.

### GetLockToAp

`func (o *ClientBatchSetting) GetLockToAp() ClientLockToApMacListSetting`

GetLockToAp returns the LockToAp field if non-nil, zero value otherwise.

### GetLockToApOk

`func (o *ClientBatchSetting) GetLockToApOk() (*ClientLockToApMacListSetting, bool)`

GetLockToApOk returns a tuple with the LockToAp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLockToAp

`func (o *ClientBatchSetting) SetLockToAp(v ClientLockToApMacListSetting)`

SetLockToAp sets LockToAp field to given value.

### HasLockToAp

`func (o *ClientBatchSetting) HasLockToAp() bool`

HasLockToAp returns a boolean if a field has been set.

### GetMacList

`func (o *ClientBatchSetting) GetMacList() []string`

GetMacList returns the MacList field if non-nil, zero value otherwise.

### GetMacListOk

`func (o *ClientBatchSetting) GetMacListOk() (*[]string, bool)`

GetMacListOk returns a tuple with the MacList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacList

`func (o *ClientBatchSetting) SetMacList(v []string)`

SetMacList sets MacList field to given value.

### HasMacList

`func (o *ClientBatchSetting) HasMacList() bool`

HasMacList returns a boolean if a field has been set.

### GetRateLimit

`func (o *ClientBatchSetting) GetRateLimit() ClientRateLimitSetting`

GetRateLimit returns the RateLimit field if non-nil, zero value otherwise.

### GetRateLimitOk

`func (o *ClientBatchSetting) GetRateLimitOk() (*ClientRateLimitSetting, bool)`

GetRateLimitOk returns a tuple with the RateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRateLimit

`func (o *ClientBatchSetting) SetRateLimit(v ClientRateLimitSetting)`

SetRateLimit sets RateLimit field to given value.

### HasRateLimit

`func (o *ClientBatchSetting) HasRateLimit() bool`

HasRateLimit returns a boolean if a field has been set.

### GetScope

`func (o *ClientBatchSetting) GetScope() int32`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ClientBatchSetting) GetScopeOk() (*int32, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ClientBatchSetting) SetScope(v int32)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ClientBatchSetting) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetSearchKey

`func (o *ClientBatchSetting) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *ClientBatchSetting) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *ClientBatchSetting) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *ClientBatchSetting) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSelectAll

`func (o *ClientBatchSetting) GetSelectAll() bool`

GetSelectAll returns the SelectAll field if non-nil, zero value otherwise.

### GetSelectAllOk

`func (o *ClientBatchSetting) GetSelectAllOk() (*bool, bool)`

GetSelectAllOk returns a tuple with the SelectAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectAll

`func (o *ClientBatchSetting) SetSelectAll(v bool)`

SetSelectAll sets SelectAll field to given value.

### HasSelectAll

`func (o *ClientBatchSetting) HasSelectAll() bool`

HasSelectAll returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


