# ClientBatchCapability

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | Pointer to [**ClientQueryFiltersOpenApiVO**](ClientQueryFiltersOpenApiVO.md) | Same filter set accepted by the client grid query (POST .../clients). Ignored when selectAll is not true. | [optional] 
**HideHealthUnsupported** | Pointer to **bool** | Same meaning as the client grid query&#39;s field of the same name. Ignored when selectAll is not true. | [optional] 
**MacList** | Pointer to **[]string** | When selectAll is false (default): the target client MAC list (1..N). When selectAll is true: the MAC addresses to exclude from the matched set (may be empty). | [optional] 
**Operation** | **string** | Batch operation to check: BLOCK, UNBLOCK, RECONNECT, AUTHORIZE, UNAUTHORIZE, FORGET or CONFIG. | 
**Scope** | Pointer to **int32** | Client range selectAll resolves against, 0: all, 1: online(default), 2: offline, 3: blocked. Ignored when selectAll is not true. | [optional] 
**SearchKey** | Pointer to **string** | Same fuzzy search applied by the client grid query (POST .../clients). Ignored when selectAll is not true. | [optional] 
**SelectAll** | Pointer to **bool** | false (default): macList is the target set. true: the target set is every client matching scope/filters/searchKey, minus macList. | [optional] 

## Methods

### NewClientBatchCapability

`func NewClientBatchCapability(operation string, ) *ClientBatchCapability`

NewClientBatchCapability instantiates a new ClientBatchCapability object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientBatchCapabilityWithDefaults

`func NewClientBatchCapabilityWithDefaults() *ClientBatchCapability`

NewClientBatchCapabilityWithDefaults instantiates a new ClientBatchCapability object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *ClientBatchCapability) GetFilters() ClientQueryFiltersOpenApiVO`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ClientBatchCapability) GetFiltersOk() (*ClientQueryFiltersOpenApiVO, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ClientBatchCapability) SetFilters(v ClientQueryFiltersOpenApiVO)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ClientBatchCapability) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetHideHealthUnsupported

`func (o *ClientBatchCapability) GetHideHealthUnsupported() bool`

GetHideHealthUnsupported returns the HideHealthUnsupported field if non-nil, zero value otherwise.

### GetHideHealthUnsupportedOk

`func (o *ClientBatchCapability) GetHideHealthUnsupportedOk() (*bool, bool)`

GetHideHealthUnsupportedOk returns a tuple with the HideHealthUnsupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideHealthUnsupported

`func (o *ClientBatchCapability) SetHideHealthUnsupported(v bool)`

SetHideHealthUnsupported sets HideHealthUnsupported field to given value.

### HasHideHealthUnsupported

`func (o *ClientBatchCapability) HasHideHealthUnsupported() bool`

HasHideHealthUnsupported returns a boolean if a field has been set.

### GetMacList

`func (o *ClientBatchCapability) GetMacList() []string`

GetMacList returns the MacList field if non-nil, zero value otherwise.

### GetMacListOk

`func (o *ClientBatchCapability) GetMacListOk() (*[]string, bool)`

GetMacListOk returns a tuple with the MacList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacList

`func (o *ClientBatchCapability) SetMacList(v []string)`

SetMacList sets MacList field to given value.

### HasMacList

`func (o *ClientBatchCapability) HasMacList() bool`

HasMacList returns a boolean if a field has been set.

### GetOperation

`func (o *ClientBatchCapability) GetOperation() string`

GetOperation returns the Operation field if non-nil, zero value otherwise.

### GetOperationOk

`func (o *ClientBatchCapability) GetOperationOk() (*string, bool)`

GetOperationOk returns a tuple with the Operation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperation

`func (o *ClientBatchCapability) SetOperation(v string)`

SetOperation sets Operation field to given value.


### GetScope

`func (o *ClientBatchCapability) GetScope() int32`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ClientBatchCapability) GetScopeOk() (*int32, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ClientBatchCapability) SetScope(v int32)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ClientBatchCapability) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetSearchKey

`func (o *ClientBatchCapability) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *ClientBatchCapability) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *ClientBatchCapability) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *ClientBatchCapability) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSelectAll

`func (o *ClientBatchCapability) GetSelectAll() bool`

GetSelectAll returns the SelectAll field if non-nil, zero value otherwise.

### GetSelectAllOk

`func (o *ClientBatchCapability) GetSelectAllOk() (*bool, bool)`

GetSelectAllOk returns a tuple with the SelectAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectAll

`func (o *ClientBatchCapability) SetSelectAll(v bool)`

SetSelectAll sets SelectAll field to given value.

### HasSelectAll

`func (o *ClientBatchCapability) HasSelectAll() bool`

HasSelectAll returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


