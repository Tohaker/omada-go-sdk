# PortOrPoeScheduleQueryOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Schedule ID. | [optional] 
**Name** | Pointer to **string** | Port Schedule Name should contain 1 to 128 characters. | [optional] 
**NextExecute** | Pointer to **int64** | Show PoE Schedule next execution timestamp in milliseconds | [optional] 
**NotInDst** | Pointer to **bool** | When notInDst is true, not displayed in DST. | [optional] 
**Occurrence** | Pointer to [**BaseScheduleTimeVO**](BaseScheduleTimeVO.md) | Execution occurrence setting. Required when poeScheduleType is 1. timingType should be between 1 and 4 (1: Daily; 2: Weekly; 3: Monthly; 4: Yearly); hour should be between 0 and 23; minute should be between 0 and 59; dayOfWeek should be between 0 and 6; dayOfMonth should be between 1 and 31; monthOfYear should be between 1 and 12. | [optional] 
**PoeScheduleType** | Pointer to **int32** | PoE Schedule Type should be a value as follows: 0: PoE Supply Time Period; 1: PoE Reboot Time. Only used when scheduleType is 0. | [optional] 
**PortsMap** | Pointer to **map[string][]int32** | Ports configured in this schedule. The map key is the switch MAC address, and the map value is the set of port IDs. | [optional] 
**Resource** | Pointer to **int32** | Data Source. Resource should be a value as follows: 0: new created; 1: from template; 2: override | [optional] 
**ScheduleType** | Pointer to **int32** | Port Schedule Type should be 0 for Poe Schedule or 1 for  Port Enable Schedule. | [optional] 
**SiteId** | Pointer to **string** | Site ID | [optional] 
**Status** | Pointer to **bool** | Port Schedule Status. | [optional] 
**TurnOnTime** | Pointer to **string** | Time Range ID, cannot be empty. | [optional] 

## Methods

### NewPortOrPoeScheduleQueryOpenApiVO

`func NewPortOrPoeScheduleQueryOpenApiVO() *PortOrPoeScheduleQueryOpenApiVO`

NewPortOrPoeScheduleQueryOpenApiVO instantiates a new PortOrPoeScheduleQueryOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortOrPoeScheduleQueryOpenApiVOWithDefaults

`func NewPortOrPoeScheduleQueryOpenApiVOWithDefaults() *PortOrPoeScheduleQueryOpenApiVO`

NewPortOrPoeScheduleQueryOpenApiVOWithDefaults instantiates a new PortOrPoeScheduleQueryOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNextExecute

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetNextExecute() int64`

GetNextExecute returns the NextExecute field if non-nil, zero value otherwise.

### GetNextExecuteOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetNextExecuteOk() (*int64, bool)`

GetNextExecuteOk returns a tuple with the NextExecute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextExecute

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetNextExecute(v int64)`

SetNextExecute sets NextExecute field to given value.

### HasNextExecute

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasNextExecute() bool`

HasNextExecute returns a boolean if a field has been set.

### GetNotInDst

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetNotInDst() bool`

GetNotInDst returns the NotInDst field if non-nil, zero value otherwise.

### GetNotInDstOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetNotInDstOk() (*bool, bool)`

GetNotInDstOk returns a tuple with the NotInDst field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotInDst

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetNotInDst(v bool)`

SetNotInDst sets NotInDst field to given value.

### HasNotInDst

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasNotInDst() bool`

HasNotInDst returns a boolean if a field has been set.

### GetOccurrence

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetOccurrence() BaseScheduleTimeVO`

GetOccurrence returns the Occurrence field if non-nil, zero value otherwise.

### GetOccurrenceOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetOccurrenceOk() (*BaseScheduleTimeVO, bool)`

GetOccurrenceOk returns a tuple with the Occurrence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurrence

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetOccurrence(v BaseScheduleTimeVO)`

SetOccurrence sets Occurrence field to given value.

### HasOccurrence

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasOccurrence() bool`

HasOccurrence returns a boolean if a field has been set.

### GetPoeScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetPoeScheduleType() int32`

GetPoeScheduleType returns the PoeScheduleType field if non-nil, zero value otherwise.

### GetPoeScheduleTypeOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetPoeScheduleTypeOk() (*int32, bool)`

GetPoeScheduleTypeOk returns a tuple with the PoeScheduleType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetPoeScheduleType(v int32)`

SetPoeScheduleType sets PoeScheduleType field to given value.

### HasPoeScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasPoeScheduleType() bool`

HasPoeScheduleType returns a boolean if a field has been set.

### GetPortsMap

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetPortsMap() map[string][]int32`

GetPortsMap returns the PortsMap field if non-nil, zero value otherwise.

### GetPortsMapOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetPortsMapOk() (*map[string][]int32, bool)`

GetPortsMapOk returns a tuple with the PortsMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortsMap

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetPortsMap(v map[string][]int32)`

SetPortsMap sets PortsMap field to given value.

### HasPortsMap

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasPortsMap() bool`

HasPortsMap returns a boolean if a field has been set.

### GetResource

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetScheduleType() int32`

GetScheduleType returns the ScheduleType field if non-nil, zero value otherwise.

### GetScheduleTypeOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetScheduleTypeOk() (*int32, bool)`

GetScheduleTypeOk returns a tuple with the ScheduleType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetScheduleType(v int32)`

SetScheduleType sets ScheduleType field to given value.

### HasScheduleType

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasScheduleType() bool`

HasScheduleType returns a boolean if a field has been set.

### GetSiteId

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetSiteId() string`

GetSiteId returns the SiteId field if non-nil, zero value otherwise.

### GetSiteIdOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetSiteIdOk() (*string, bool)`

GetSiteIdOk returns a tuple with the SiteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteId

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetSiteId(v string)`

SetSiteId sets SiteId field to given value.

### HasSiteId

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasSiteId() bool`

HasSiteId returns a boolean if a field has been set.

### GetStatus

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetStatus(v bool)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTurnOnTime

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetTurnOnTime() string`

GetTurnOnTime returns the TurnOnTime field if non-nil, zero value otherwise.

### GetTurnOnTimeOk

`func (o *PortOrPoeScheduleQueryOpenApiVO) GetTurnOnTimeOk() (*string, bool)`

GetTurnOnTimeOk returns a tuple with the TurnOnTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTurnOnTime

`func (o *PortOrPoeScheduleQueryOpenApiVO) SetTurnOnTime(v string)`

SetTurnOnTime sets TurnOnTime field to given value.

### HasTurnOnTime

`func (o *PortOrPoeScheduleQueryOpenApiVO) HasTurnOnTime() bool`

HasTurnOnTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


